package icefire_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/tamnd/icefire-cli/icefire"
)

func newTestClient(ts *httptest.Server) *icefire.Client {
	cfg := icefire.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 0
	return icefire.NewClient(cfg)
}

// TestUserAgent checks every request carries icefire-cli in User-Agent.
func TestUserAgent(t *testing.T) {
	var gotUA string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUA = r.Header.Get("User-Agent")
		resp := []any{}
		b, _ := json.Marshal(resp)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(b)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	_, _ = c.ListBooks(context.Background(), 5)

	if !strings.Contains(gotUA, "icefire-cli") {
		t.Errorf("User-Agent = %q, want it to contain icefire-cli", gotUA)
	}
}

// TestListBooks checks that books list is parsed: name, isbn, authors, pages.
func TestListBooks(t *testing.T) {
	fixture := []any{
		map[string]any{
			"url":           "https://anapioficeandfire.com/api/books/1",
			"name":          "A Game of Thrones",
			"isbn":          "978-0553103540",
			"authors":       []any{"George R. R. Martin"},
			"numberOfPages": 694,
			"publisher":     "Bantam Books",
			"released":      "1996-08-01T00:00:00",
		},
	}
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := json.Marshal(fixture)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(b)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	books, err := c.ListBooks(context.Background(), 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(books) != 1 {
		t.Fatalf("got %d books, want 1", len(books))
	}
	bk := books[0]
	if bk.ID != 1 {
		t.Errorf("ID = %d, want 1", bk.ID)
	}
	if bk.Name != "A Game of Thrones" {
		t.Errorf("Name = %q", bk.Name)
	}
	if bk.Pages != 694 {
		t.Errorf("Pages = %d, want 694", bk.Pages)
	}
	if len(bk.Authors) == 0 || bk.Authors[0] != "George R. R. Martin" {
		t.Errorf("Authors = %v", bk.Authors)
	}
}

// TestGetBook checks that a single book is parsed with all fields.
func TestGetBook(t *testing.T) {
	fixture := map[string]any{
		"url":           "https://anapioficeandfire.com/api/books/1",
		"name":          "A Game of Thrones",
		"isbn":          "978-0553103540",
		"authors":       []any{"George R. R. Martin"},
		"numberOfPages": 694,
		"publisher":     "Bantam Books",
		"released":      "1996-08-01T00:00:00",
	}
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := json.Marshal(fixture)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(b)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	bk, err := c.GetBook(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if bk.ISBN != "978-0553103540" {
		t.Errorf("ISBN = %q", bk.ISBN)
	}
	if bk.Publisher != "Bantam Books" {
		t.Errorf("Publisher = %q", bk.Publisher)
	}
}

// TestListCharacters checks character list is parsed: name, aliases.
func TestListCharacters(t *testing.T) {
	fixture := []any{
		map[string]any{
			"url":      "https://anapioficeandfire.com/api/characters/583",
			"name":     "Jon Snow",
			"gender":   "Male",
			"culture":  "Northmen",
			"aliases":  []any{"Lord Snow", "The Bastard of Winterfell"},
			"tvSeries": []any{"Season 1", "Season 2"},
			"playedBy": []any{"Kit Harington"},
		},
	}
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := json.Marshal(fixture)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(b)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	chars, err := c.ListCharacters(context.Background(), "", 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(chars) != 1 {
		t.Fatalf("got %d characters, want 1", len(chars))
	}
	ch := chars[0]
	if ch.ID != 583 {
		t.Errorf("ID = %d, want 583", ch.ID)
	}
	if ch.Name != "Jon Snow" {
		t.Errorf("Name = %q", ch.Name)
	}
	if len(ch.Aliases) == 0 {
		t.Error("expected non-empty Aliases")
	}
}

// TestSearchCharactersByName checks name query param is forwarded.
func TestSearchCharactersByName(t *testing.T) {
	var gotQuery string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		resp := []any{}
		b, _ := json.Marshal(resp)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(b)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	_, err := c.ListCharacters(context.Background(), "Daenerys", 5)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(gotQuery, "name=Daenerys") {
		t.Errorf("query %q should contain name=Daenerys", gotQuery)
	}
}

// TestListHouses checks houses list is parsed: name, region, words.
func TestListHouses(t *testing.T) {
	fixture := []any{
		map[string]any{
			"url":         "https://anapioficeandfire.com/api/houses/362",
			"name":        "House Stark of Winterfell",
			"region":      "The North",
			"words":       "Winter is Coming",
			"seats":       []any{"Winterfell"},
			"coatOfArms":  "A running grey direwolf",
			"currentLord": "https://anapioficeandfire.com/api/characters/583",
		},
	}
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := json.Marshal(fixture)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(b)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	houses, err := c.ListHouses(context.Background(), "", 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(houses) != 1 {
		t.Fatalf("got %d houses, want 1", len(houses))
	}
	h := houses[0]
	if h.ID != 362 {
		t.Errorf("ID = %d, want 362", h.ID)
	}
	if h.Words != "Winter is Coming" {
		t.Errorf("Words = %q", h.Words)
	}
	if h.Seat != "Winterfell" {
		t.Errorf("Seat = %q", h.Seat)
	}
}

// TestExtractID checks ID extraction from API URLs.
func TestExtractID(t *testing.T) {
	cases := []struct {
		url  string
		want int
	}{
		{"https://anapioficeandfire.com/api/characters/583", 583},
		{"https://anapioficeandfire.com/api/books/1", 1},
		{"https://anapioficeandfire.com/api/houses/362", 362},
		{"https://anapioficeandfire.com/api/characters/1303", 1303},
	}
	for _, tc := range cases {
		got := icefire.ExtractID(tc.url)
		if got != tc.want {
			t.Errorf("ExtractID(%q) = %d, want %d", tc.url, got, tc.want)
		}
	}
}

// TestRetryOn503 checks that the client retries on 503 and succeeds.
func TestRetryOn503(t *testing.T) {
	var hits int
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		resp := []any{}
		b, _ := json.Marshal(resp)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(b)
	}))
	defer ts.Close()

	cfg := icefire.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 0
	cfg.Retries = 5
	c := icefire.NewClient(cfg)

	start := time.Now()
	_, err := c.ListBooks(context.Background(), 5)
	if err != nil {
		t.Fatal(err)
	}
	if hits != 3 {
		t.Errorf("server saw %d hits, want 3", hits)
	}
	if time.Since(start) < 500*time.Millisecond {
		t.Error("retries did not back off")
	}
}
