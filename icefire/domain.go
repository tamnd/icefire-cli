package icefire

import (
	"context"
	"fmt"
	"strconv"

	"github.com/tamnd/any-cli/kit"
	"github.com/tamnd/any-cli/kit/errs"
)

func init() { kit.Register(Domain{}) }

// Domain is the icefire driver.
type Domain struct{}

// Info describes the scheme, hostnames, and binary identity.
func (Domain) Info() kit.DomainInfo {
	return kit.DomainInfo{
		Scheme: "icefire",
		Hosts:  []string{Host},
		Identity: kit.Identity{
			Binary: "icefire",
			Short:  "A command line for An API of Ice and Fire.",
			Long: `A command line for An API of Ice and Fire (anapioficeandfire.com).

icefire reads books, characters, and houses from the public ASOIAF/Game of
Thrones API over HTTPS, shapes the data into clean records, and prints output
that pipes into the rest of your tools. No API key required.`,
			Site: Host,
			Repo: "https://github.com/tamnd/icefire-cli",
		},
	}
}

// Register installs the client factory and every operation onto app.
func (Domain) Register(app *kit.App) {
	app.SetClient(newClient)

	kit.Handle(app, kit.OpMeta{Name: "books", Group: "read", List: true,
		Summary: "List all books (--limit flag)"}, listBooks)

	kit.Handle(app, kit.OpMeta{Name: "book", Group: "read", Single: true,
		Summary: "Get a book by ID",
		Args:    []kit.Arg{{Name: "id", Help: "book numeric ID"}}}, getBook)

	kit.Handle(app, kit.OpMeta{Name: "characters", Group: "read", List: true,
		Summary: "List or search characters (--name, --limit flags)"}, listCharacters)

	kit.Handle(app, kit.OpMeta{Name: "character", Group: "read", Single: true,
		Summary: "Get a character by ID",
		Args:    []kit.Arg{{Name: "id", Help: "character numeric ID"}}}, getCharacter)

	kit.Handle(app, kit.OpMeta{Name: "houses", Group: "read", List: true,
		Summary: "List or search houses (--name, --limit flags)"}, listHouses)

	kit.Handle(app, kit.OpMeta{Name: "house", Group: "read", Single: true,
		Summary: "Get a house by ID",
		Args:    []kit.Arg{{Name: "id", Help: "house numeric ID"}}}, getHouse)
}

// newClient builds the Client from kit config.
func newClient(_ context.Context, cfg kit.Config) (any, error) {
	c := DefaultConfig()
	if cfg.UserAgent != "" {
		c.UserAgent = cfg.UserAgent
	}
	if cfg.Rate > 0 {
		c.Rate = cfg.Rate
	}
	if cfg.Retries > 0 {
		c.Retries = cfg.Retries
	}
	if cfg.Timeout > 0 {
		c.Timeout = cfg.Timeout
	}
	return NewClient(c), nil
}

// --- input structs ---

type booksInput struct {
	Limit  int     `kit:"flag,inherit" help:"max results"`
	Client *Client `kit:"inject"`
}

type bookInput struct {
	ID     string  `kit:"arg" help:"book numeric ID"`
	Client *Client `kit:"inject"`
}

type charactersInput struct {
	Name   string  `kit:"flag" help:"filter by name"`
	Limit  int     `kit:"flag,inherit" help:"max results"`
	Client *Client `kit:"inject"`
}

type characterInput struct {
	ID     string  `kit:"arg" help:"character numeric ID"`
	Client *Client `kit:"inject"`
}

type housesInput struct {
	Name   string  `kit:"flag" help:"filter by name"`
	Limit  int     `kit:"flag,inherit" help:"max results"`
	Client *Client `kit:"inject"`
}

type houseInput struct {
	ID     string  `kit:"arg" help:"house numeric ID"`
	Client *Client `kit:"inject"`
}

// --- handlers ---

func listBooks(ctx context.Context, in booksInput, emit func(*Book) error) error {
	items, err := in.Client.ListBooks(ctx, in.Limit)
	if err != nil {
		return err
	}
	for i := range items {
		if err := emit(&items[i]); err != nil {
			return err
		}
	}
	return nil
}

func getBook(ctx context.Context, in bookInput, emit func(*Book) error) error {
	id, err := strconv.Atoi(in.ID)
	if err != nil {
		return errs.Usage("book id must be a number, got %q", in.ID)
	}
	item, err := in.Client.GetBook(ctx, id)
	if err != nil {
		return err
	}
	return emit(item)
}

func listCharacters(ctx context.Context, in charactersInput, emit func(*Character) error) error {
	items, err := in.Client.ListCharacters(ctx, in.Name, in.Limit)
	if err != nil {
		return err
	}
	for i := range items {
		if err := emit(&items[i]); err != nil {
			return err
		}
	}
	return nil
}

func getCharacter(ctx context.Context, in characterInput, emit func(*Character) error) error {
	id, err := strconv.Atoi(in.ID)
	if err != nil {
		return errs.Usage("character id must be a number, got %q", in.ID)
	}
	item, err := in.Client.GetCharacter(ctx, id)
	if err != nil {
		return err
	}
	return emit(item)
}

func listHouses(ctx context.Context, in housesInput, emit func(*House) error) error {
	items, err := in.Client.ListHouses(ctx, in.Name, in.Limit)
	if err != nil {
		return err
	}
	for i := range items {
		if err := emit(&items[i]); err != nil {
			return err
		}
	}
	return nil
}

func getHouse(ctx context.Context, in houseInput, emit func(*House) error) error {
	id, err := strconv.Atoi(in.ID)
	if err != nil {
		return errs.Usage("house id must be a number, got %q", in.ID)
	}
	item, err := in.Client.GetHouse(ctx, id)
	if err != nil {
		return err
	}
	return emit(item)
}

// Classify turns a URL or ID into (type, id).
func (Domain) Classify(input string) (string, string, error) {
	return "character", input, nil
}

// Locate returns the live https URL for a (type, id).
func (Domain) Locate(t, id string) (string, error) {
	switch t {
	case "book":
		return fmt.Sprintf("https://%s/api/books/%s", Host, id), nil
	case "character":
		return fmt.Sprintf("https://%s/api/characters/%s", Host, id), nil
	case "house":
		return fmt.Sprintf("https://%s/api/houses/%s", Host, id), nil
	default:
		return "", errs.Usage("icefire has no resource type %q", t)
	}
}
