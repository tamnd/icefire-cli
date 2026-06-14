// Package icefire is the library behind the icefire command line:
// the HTTP client, request shaping, and typed data models for An API of Ice
// and Fire (https://anapioficeandfire.com/api).
//
// No API key is required. The Client paces requests, sets a real User-Agent,
// and retries transient failures (429 and 5xx).
package icefire

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// DefaultUserAgent identifies the client to the Ice and Fire API.
const DefaultUserAgent = "icefire-cli/0.1.0 (github.com/tamnd/icefire-cli)"

// Host is the API hostname.
const Host = "anapioficeandfire.com"

// BaseURL is the root every API request is built from.
const BaseURL = "https://" + Host + "/api"

// Book holds the public data about a single ASOIAF book.
type Book struct {
	ID        int      `json:"id"`
	Name      string   `json:"name"`
	ISBN      string   `json:"isbn"`
	Authors   []string `json:"authors"`
	Pages     int      `json:"pages"`
	Publisher string   `json:"publisher"`
	Released  string   `json:"released"`
	URL       string   `json:"url"`
}

// Character holds the public data about a single ASOIAF character.
type Character struct {
	ID       int      `json:"id"`
	Name     string   `json:"name"`
	Gender   string   `json:"gender,omitempty"`
	Culture  string   `json:"culture,omitempty"`
	Born     string   `json:"born,omitempty"`
	Died     string   `json:"died,omitempty"`
	Titles   []string `json:"titles,omitempty"`
	Aliases  []string `json:"aliases,omitempty"`
	TvSeries []string `json:"tv_series,omitempty"`
	PlayedBy []string `json:"played_by,omitempty"`
	URL      string   `json:"url"`
}

// House holds the public data about a single ASOIAF house.
type House struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Region      string `json:"region,omitempty"`
	Words       string `json:"words,omitempty"`
	Seat        string `json:"seat,omitempty"`
	CoatOfArms  string `json:"coat_of_arms,omitempty"`
	CurrentLord string `json:"current_lord,omitempty"`
	URL         string `json:"url"`
}

// --- wire types ---

type wireBook struct {
	URL           string   `json:"url"`
	Name          string   `json:"name"`
	ISBN          string   `json:"isbn"`
	Authors       []string `json:"authors"`
	NumberOfPages int      `json:"numberOfPages"`
	Publisher     string   `json:"publisher"`
	Released      string   `json:"released"`
}

type wireCharacter struct {
	URL      string   `json:"url"`
	Name     string   `json:"name"`
	Gender   string   `json:"gender"`
	Culture  string   `json:"culture"`
	Born     string   `json:"born"`
	Died     string   `json:"died"`
	Titles   []string `json:"titles"`
	Aliases  []string `json:"aliases"`
	TvSeries []string `json:"tvSeries"`
	PlayedBy []string `json:"playedBy"`
}

type wireHouse struct {
	URL         string   `json:"url"`
	Name        string   `json:"name"`
	Region      string   `json:"region"`
	Words       string   `json:"words"`
	Seats       []string `json:"seats"`
	CoatOfArms  string   `json:"coatOfArms"`
	CurrentLord string   `json:"currentLord"`
}

// Config holds all tunable parameters for the Client.
type Config struct {
	BaseURL   string
	UserAgent string
	Rate      time.Duration
	Timeout   time.Duration
	Retries   int
}

// DefaultConfig returns a Config with sensible defaults.
func DefaultConfig() Config {
	return Config{
		BaseURL:   BaseURL,
		UserAgent: DefaultUserAgent,
		Rate:      200 * time.Millisecond,
		Timeout:   30 * time.Second,
		Retries:   3,
	}
}

// Client talks to the An API of Ice and Fire API.
type Client struct {
	cfg  Config
	http *http.Client
	mu   sync.Mutex
	last time.Time
}

// NewClient returns a Client with the given configuration.
func NewClient(cfg Config) *Client {
	return &Client{
		cfg:  cfg,
		http: &http.Client{Timeout: cfg.Timeout},
	}
}

// ListBooks returns books up to the given limit.
func (c *Client) ListBooks(ctx context.Context, limit int) ([]Book, error) {
	if limit <= 0 {
		limit = 10
	}
	params := url.Values{}
	params.Set("page", "1")
	params.Set("pageSize", fmt.Sprintf("%d", limit))
	rawURL := c.cfg.BaseURL + "/books?" + params.Encode()

	body, err := c.get(ctx, rawURL)
	if err != nil {
		return nil, err
	}
	var ws []wireBook
	if err := json.Unmarshal(body, &ws); err != nil {
		return nil, fmt.Errorf("parse books: %w", err)
	}
	return flattenBooks(ws), nil
}

// GetBook fetches a single book by numeric ID.
func (c *Client) GetBook(ctx context.Context, id int) (*Book, error) {
	rawURL := fmt.Sprintf("%s/books/%d", c.cfg.BaseURL, id)
	body, err := c.get(ctx, rawURL)
	if err != nil {
		return nil, err
	}
	var w wireBook
	if err := json.Unmarshal(body, &w); err != nil {
		return nil, fmt.Errorf("parse book %d: %w", id, err)
	}
	b := flattenBook(w)
	return &b, nil
}

// ListCharacters lists or searches characters. If name is non-empty, it
// filters by name.
func (c *Client) ListCharacters(ctx context.Context, name string, limit int) ([]Character, error) {
	if limit <= 0 {
		limit = 10
	}
	params := url.Values{}
	params.Set("page", "1")
	params.Set("pageSize", fmt.Sprintf("%d", limit))
	if name != "" {
		params.Set("name", name)
	}
	rawURL := c.cfg.BaseURL + "/characters?" + params.Encode()

	body, err := c.get(ctx, rawURL)
	if err != nil {
		return nil, err
	}
	var ws []wireCharacter
	if err := json.Unmarshal(body, &ws); err != nil {
		return nil, fmt.Errorf("parse characters: %w", err)
	}
	return flattenCharacters(ws), nil
}

// GetCharacter fetches a single character by numeric ID.
func (c *Client) GetCharacter(ctx context.Context, id int) (*Character, error) {
	rawURL := fmt.Sprintf("%s/characters/%d", c.cfg.BaseURL, id)
	body, err := c.get(ctx, rawURL)
	if err != nil {
		return nil, err
	}
	var w wireCharacter
	if err := json.Unmarshal(body, &w); err != nil {
		return nil, fmt.Errorf("parse character %d: %w", id, err)
	}
	ch := flattenCharacter(w)
	return &ch, nil
}

// ListHouses lists or searches houses. If name is non-empty, it filters by name.
func (c *Client) ListHouses(ctx context.Context, name string, limit int) ([]House, error) {
	if limit <= 0 {
		limit = 10
	}
	params := url.Values{}
	params.Set("page", "1")
	params.Set("pageSize", fmt.Sprintf("%d", limit))
	if name != "" {
		params.Set("name", name)
	}
	rawURL := c.cfg.BaseURL + "/houses?" + params.Encode()

	body, err := c.get(ctx, rawURL)
	if err != nil {
		return nil, err
	}
	var ws []wireHouse
	if err := json.Unmarshal(body, &ws); err != nil {
		return nil, fmt.Errorf("parse houses: %w", err)
	}
	return flattenHouses(ws), nil
}

// GetHouse fetches a single house by numeric ID.
func (c *Client) GetHouse(ctx context.Context, id int) (*House, error) {
	rawURL := fmt.Sprintf("%s/houses/%d", c.cfg.BaseURL, id)
	body, err := c.get(ctx, rawURL)
	if err != nil {
		return nil, err
	}
	var w wireHouse
	if err := json.Unmarshal(body, &w); err != nil {
		return nil, fmt.Errorf("parse house %d: %w", id, err)
	}
	h := flattenHouse(w)
	return &h, nil
}

// get fetches a URL and returns the body, pacing and retrying as configured.
func (c *Client) get(ctx context.Context, rawURL string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= c.cfg.Retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff(attempt)):
			}
		}
		body, retry, err := c.do(ctx, rawURL)
		if err == nil {
			return body, nil
		}
		lastErr = err
		if !retry {
			return nil, err
		}
	}
	return nil, fmt.Errorf("get %s: %w", rawURL, lastErr)
}

func (c *Client) do(ctx context.Context, rawURL string) (body []byte, retry bool, err error) {
	c.pace()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.cfg.UserAgent)
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		return nil, true, fmt.Errorf("http %d", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("http %d", resp.StatusCode)
	}

	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, true, err
	}
	return b, false, nil
}

func (c *Client) pace() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cfg.Rate <= 0 {
		return
	}
	if wait := c.cfg.Rate - time.Since(c.last); wait > 0 {
		time.Sleep(wait)
	}
	c.last = time.Now()
}

func backoff(attempt int) time.Duration {
	d := time.Duration(attempt) * 500 * time.Millisecond
	if d > 5*time.Second {
		d = 5 * time.Second
	}
	return d
}

// ExtractID extracts the numeric ID from an API resource URL.
// For example: https://anapioficeandfire.com/api/characters/583 -> 583
func ExtractID(rawURL string) int {
	parts := strings.Split(strings.TrimRight(rawURL, "/"), "/")
	if len(parts) == 0 {
		return 0
	}
	id, _ := strconv.Atoi(parts[len(parts)-1])
	return id
}

// --- flatten helpers ---

func flattenBook(w wireBook) Book {
	return Book{
		ID:        ExtractID(w.URL),
		Name:      w.Name,
		ISBN:      w.ISBN,
		Authors:   w.Authors,
		Pages:     w.NumberOfPages,
		Publisher: w.Publisher,
		Released:  w.Released,
		URL:       w.URL,
	}
}

func flattenBooks(ws []wireBook) []Book {
	out := make([]Book, len(ws))
	for i, w := range ws {
		out[i] = flattenBook(w)
	}
	return out
}

func flattenCharacter(w wireCharacter) Character {
	return Character{
		ID:       ExtractID(w.URL),
		Name:     w.Name,
		Gender:   w.Gender,
		Culture:  w.Culture,
		Born:     w.Born,
		Died:     w.Died,
		Titles:   w.Titles,
		Aliases:  w.Aliases,
		TvSeries: w.TvSeries,
		PlayedBy: w.PlayedBy,
		URL:      w.URL,
	}
}

func flattenCharacters(ws []wireCharacter) []Character {
	out := make([]Character, len(ws))
	for i, w := range ws {
		out[i] = flattenCharacter(w)
	}
	return out
}

func flattenHouse(w wireHouse) House {
	seat := ""
	if len(w.Seats) > 0 {
		seat = w.Seats[0]
	}
	return House{
		ID:          ExtractID(w.URL),
		Name:        w.Name,
		Region:      w.Region,
		Words:       w.Words,
		Seat:        seat,
		CoatOfArms:  w.CoatOfArms,
		CurrentLord: w.CurrentLord,
		URL:         w.URL,
	}
}

func flattenHouses(ws []wireHouse) []House {
	out := make([]House, len(ws))
	for i, w := range ws {
		out[i] = flattenHouse(w)
	}
	return out
}
