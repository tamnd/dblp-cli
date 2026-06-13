package dblp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// newTestClient returns a Client pointed at srv.URL with pacing and retries set
// for fast unit tests.
func newTestClient(baseURL string) *Client {
	cfg := DefaultConfig()
	cfg.BaseURL = baseURL
	cfg.Rate = 0
	cfg.Retries = 3
	return NewClient(cfg)
}

func publResponse(hits []map[string]any) []byte {
	resp := map[string]any{
		"result": map[string]any{
			"hits": map[string]any{
				"@total": "1",
				"@sent":  "1",
				"hit":    hits,
			},
		},
	}
	b, _ := json.Marshal(resp)
	return b
}

func authorResponse(hits []map[string]any) []byte {
	resp := map[string]any{
		"result": map[string]any{
			"hits": map[string]any{
				"@total": "1",
				"@sent":  "1",
				"hit":    hits,
			},
		},
	}
	b, _ := json.Marshal(resp)
	return b
}

func TestSearchPublicationsArrayAuthors(t *testing.T) {
	fixture := publResponse([]map[string]any{
		{
			"@score": "3",
			"@id":    "1",
			"info": map[string]any{
				"authors": map[string]any{
					"author": []map[string]any{
						{"@pid": "a/AuthorOne", "text": "Author One"},
						{"@pid": "b/AuthorTwo", "text": "Author Two"},
					},
				},
				"title": "Multi Author Paper",
				"venue": "ICML",
				"year":  "2023",
				"type":  "Conference and Workshop Papers",
				"url":   "https://dblp.org/rec/conf/icml/test23",
			},
		},
	})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	c := newTestClient(srv.URL)
	pubs, err := c.SearchPublications(context.Background(), "multi author", 10, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(pubs) != 1 {
		t.Fatalf("want 1 publication, got %d", len(pubs))
	}
	want := "Author One, Author Two"
	if pubs[0].Authors != want {
		t.Errorf("Authors = %q, want %q", pubs[0].Authors, want)
	}
}

func TestSearchPublicationsSingleAuthor(t *testing.T) {
	fixture := publResponse([]map[string]any{
		{
			"@score": "3",
			"@id":    "2",
			"info": map[string]any{
				"authors": map[string]any{
					"author": map[string]any{
						"@pid": "h/HintonGeoffrey",
						"text": "Geoffrey E. Hinton",
					},
				},
				"title": "Single Author Paper",
				"venue": "NeurIPS",
				"year":  "2019",
				"type":  "Conference and Workshop Papers",
				"url":   "https://dblp.org/rec/conf/nips/Hinton19",
			},
		},
	})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	c := newTestClient(srv.URL)
	pubs, err := c.SearchPublications(context.Background(), "single author", 10, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(pubs) != 1 {
		t.Fatalf("want 1 publication, got %d", len(pubs))
	}
	if pubs[0].Authors != "Geoffrey E. Hinton" {
		t.Errorf("Authors = %q, want %q", pubs[0].Authors, "Geoffrey E. Hinton")
	}
}

func TestSearchPublicationsYearFilter(t *testing.T) {
	fixture := publResponse([]map[string]any{
		{
			"@score": "3",
			"@id":    "10",
			"info": map[string]any{
				"authors": map[string]any{"author": map[string]any{"@pid": "x/X", "text": "X"}},
				"title":   "Old Paper",
				"venue":   "ICML",
				"year":    "2022",
				"type":    "Conference and Workshop Papers",
				"url":     "https://dblp.org/rec/conf/icml/old22",
			},
		},
		{
			"@score": "2",
			"@id":    "11",
			"info": map[string]any{
				"authors": map[string]any{"author": map[string]any{"@pid": "y/Y", "text": "Y"}},
				"title":   "New Paper",
				"venue":   "ICML",
				"year":    "2024",
				"type":    "Conference and Workshop Papers",
				"url":     "https://dblp.org/rec/conf/icml/new24",
			},
		},
	})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	c := newTestClient(srv.URL)
	pubs, err := c.SearchPublications(context.Background(), "paper", 10, "2024")
	if err != nil {
		t.Fatal(err)
	}
	if len(pubs) != 1 {
		t.Fatalf("want 1 publication after year filter, got %d", len(pubs))
	}
	if pubs[0].Year != "2024" {
		t.Errorf("Year = %q, want 2024", pubs[0].Year)
	}
	if pubs[0].Title != "New Paper" {
		t.Errorf("Title = %q, want 'New Paper'", pubs[0].Title)
	}
}

func TestSearchAuthors(t *testing.T) {
	fixture := authorResponse([]map[string]any{
		{
			"@score": "5",
			"@id":    "pid/h/HintonGeoffrey",
			"info": map[string]any{
				"author": "Geoffrey E. Hinton",
				"url":    "https://dblp.org/pid/h/HintonGeoffrey",
			},
		},
		{
			"@score": "3",
			"@id":    "pid/b/Bengio",
			"info": map[string]any{
				"author": "Yoshua Bengio",
				"url":    "https://dblp.org/pid/b/Bengio",
			},
		},
	})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	c := newTestClient(srv.URL)
	authors, err := c.SearchAuthors(context.Background(), "Hinton", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(authors) != 2 {
		t.Fatalf("want 2 authors, got %d", len(authors))
	}
	if authors[0].Name != "Geoffrey E. Hinton" {
		t.Errorf("authors[0].Name = %q, want 'Geoffrey E. Hinton'", authors[0].Name)
	}
	if !strings.Contains(authors[0].URL, "HintonGeoffrey") {
		t.Errorf("authors[0].URL = %q, want it to contain 'HintonGeoffrey'", authors[0].URL)
	}
	if authors[1].Rank != 2 {
		t.Errorf("authors[1].Rank = %d, want 2", authors[1].Rank)
	}
}

func TestSearchVenues(t *testing.T) {
	fixture := authorResponse([]map[string]any{
		{
			"@score": "5",
			"@id":    "conf/nips",
			"info": map[string]any{
				"venue":   "NeurIPS",
				"acronym": "NeurIPS",
				"type":    "Conference or Workshop",
				"url":     "https://dblp.org/db/conf/nips/",
			},
		},
		{
			"@score": "4",
			"@id":    "conf/icml",
			"info": map[string]any{
				"venue":   "ICML",
				"acronym": "ICML",
				"type":    "Conference or Workshop",
				"url":     "https://dblp.org/db/conf/icml/",
			},
		},
	})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	c := newTestClient(srv.URL)
	venues, err := c.SearchVenues(context.Background(), "NeurIPS", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(venues) != 2 {
		t.Fatalf("want 2 venues, got %d", len(venues))
	}
	if venues[0].Name != "NeurIPS" {
		t.Errorf("venues[0].Name = %q, want 'NeurIPS'", venues[0].Name)
	}
	if venues[0].Type != "Conference or Workshop" {
		t.Errorf("venues[0].Type = %q, want 'Conference or Workshop'", venues[0].Type)
	}
}

func TestGetSendsUserAgent(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("request carried no User-Agent")
		}
		_, _ = w.Write([]byte(`{"result":{"hits":{"hit":[]}}}`))
	}))
	defer srv.Close()

	c := newTestClient(srv.URL)
	_, err := c.SearchAuthors(context.Background(), "test", 5)
	if err != nil {
		t.Fatal(err)
	}
}

func TestRetryOn503(t *testing.T) {
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte(`{"result":{"hits":{"hit":[]}}}`))
	}))
	defer srv.Close()

	cfg := DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0
	cfg.Retries = 5
	c := NewClient(cfg)

	start := time.Now()
	_, err := c.SearchAuthors(context.Background(), "test", 5)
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
