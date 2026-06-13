// Package dblp is the library behind the dblp command: the HTTP client,
// request shaping, and the typed data models for the DBLP computer science
// bibliography.
//
// The DBLP search API is open and requires no key. Three endpoints cover
// publications, authors, and venues. Responses are JSON with a consistent
// result/hits envelope.
package dblp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// DefaultUserAgent identifies the client to DBLP.
const DefaultUserAgent = "dblp/dev (+https://github.com/tamnd/dblp-cli)"

// ErrNotFound is returned when an endpoint returns a null or empty result.
var ErrNotFound = errors.New("not found")

// Config holds constructor parameters.
type Config struct {
	BaseURL   string
	UserAgent string
	Rate      time.Duration
	Retries   int
	Timeout   time.Duration
}

// DefaultConfig returns sensible defaults.
func DefaultConfig() Config {
	return Config{
		BaseURL:   "https://dblp.org",
		UserAgent: DefaultUserAgent,
		Rate:      200 * time.Millisecond,
		Retries:   3,
		Timeout:   30 * time.Second,
	}
}

// Client talks to the DBLP search API.
type Client struct {
	httpClient *http.Client
	baseURL    string
	userAgent  string
	rate       time.Duration
	retries    int
	mu         sync.Mutex
	last       time.Time
}

// NewClient returns a Client with the given config.
func NewClient(cfg Config) *Client {
	base := strings.TrimRight(cfg.BaseURL, "/")
	if base == "" {
		base = "https://dblp.org"
	}
	return &Client{
		httpClient: &http.Client{Timeout: cfg.Timeout},
		baseURL:    base,
		userAgent:  cfg.UserAgent,
		rate:       cfg.Rate,
		retries:    cfg.Retries,
	}
}

// ─── wire types ──────────────────────────────────────────────────────────────

type searchResult struct {
	Result struct {
		Hits struct {
			Total string   `json:"@total"`
			Sent  string   `json:"@sent"`
			Hit   []rawHit `json:"hit"`
		} `json:"hits"`
	} `json:"result"`
}

type rawHit struct {
	Score string          `json:"@score"`
	ID    string          `json:"@id"`
	Info  json.RawMessage `json:"info"`
}

type publInfo struct {
	Authors wireAuthors `json:"authors"`
	Title   string      `json:"title"`
	Venue   string      `json:"venue"`
	Year    string      `json:"year"`
	Type    string      `json:"type"`
	Access  string      `json:"access"`
	Key     string      `json:"key"`
	DOI     string      `json:"doi"`
	URL     string      `json:"url"`
}

type wireAuthors struct {
	Author json.RawMessage `json:"author"`
}

type wireAuthor struct {
	PID  string `json:"@pid"`
	Text string `json:"text"`
}

type authorInfo struct {
	Author string `json:"author"`
	URL    string `json:"url"`
}

type venueInfo struct {
	Venue   string `json:"venue"`
	Acronym string `json:"acronym"`
	Type    string `json:"type"`
	URL     string `json:"url"`
}

// parseAuthors handles the polymorphic authors.author field which is either
// a JSON object (single author) or a JSON array (multiple authors).
func parseAuthors(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	// Try array first.
	var arr []wireAuthor
	if json.Unmarshal(raw, &arr) == nil {
		names := make([]string, 0, len(arr))
		for _, a := range arr {
			if a.Text != "" {
				names = append(names, a.Text)
			}
		}
		return strings.Join(names, ", ")
	}
	// Fall back to single object.
	var one wireAuthor
	if json.Unmarshal(raw, &one) == nil {
		return one.Text
	}
	return ""
}

// ─── search methods ──────────────────────────────────────────────────────────

// SearchPublications searches DBLP publications. If year is non-empty the
// results are filtered client-side to that year only.
func (c *Client) SearchPublications(ctx context.Context, query string, limit int, year string) ([]Publication, error) {
	if limit <= 0 {
		limit = 20
	}
	// Fetch more if we will filter by year to account for the drop.
	fetch := limit
	if year != "" {
		fetch = limit * 5
		if fetch < 100 {
			fetch = 100
		}
	}
	params := url.Values{}
	params.Set("q", query)
	params.Set("h", fmt.Sprintf("%d", fetch))
	params.Set("format", "json")

	rawURL := c.baseURL + "/search/publ/api?" + params.Encode()
	var resp searchResult
	if err := c.getJSON(ctx, rawURL, &resp); err != nil {
		return nil, err
	}

	var out []Publication
	for _, hit := range resp.Result.Hits.Hit {
		var info publInfo
		if err := json.Unmarshal(hit.Info, &info); err != nil {
			continue
		}
		if year != "" && info.Year != year {
			continue
		}
		out = append(out, Publication{
			Rank:    len(out) + 1,
			Title:   info.Title,
			Authors: parseAuthors(info.Authors.Author),
			Venue:   info.Venue,
			Year:    info.Year,
			Type:    info.Type,
			Access:  info.Access,
			URL:     info.URL,
		})
		if len(out) >= limit {
			break
		}
	}
	return out, nil
}

// SearchAuthors searches DBLP for researchers by name.
func (c *Client) SearchAuthors(ctx context.Context, query string, limit int) ([]Author, error) {
	if limit <= 0 {
		limit = 20
	}
	params := url.Values{}
	params.Set("q", query)
	params.Set("h", fmt.Sprintf("%d", limit))
	params.Set("format", "json")

	rawURL := c.baseURL + "/search/author/api?" + params.Encode()
	var resp searchResult
	if err := c.getJSON(ctx, rawURL, &resp); err != nil {
		return nil, err
	}

	var out []Author
	for _, hit := range resp.Result.Hits.Hit {
		var info authorInfo
		if err := json.Unmarshal(hit.Info, &info); err != nil {
			continue
		}
		out = append(out, Author{
			Rank: len(out) + 1,
			Name: info.Author,
			URL:  info.URL,
		})
		if len(out) >= limit {
			break
		}
	}
	return out, nil
}

// SearchVenues searches DBLP for conferences and journals by name or abbreviation.
func (c *Client) SearchVenues(ctx context.Context, query string, limit int) ([]Venue, error) {
	if limit <= 0 {
		limit = 20
	}
	params := url.Values{}
	params.Set("q", query)
	params.Set("h", fmt.Sprintf("%d", limit))
	params.Set("format", "json")

	rawURL := c.baseURL + "/search/venue/api?" + params.Encode()
	var resp searchResult
	if err := c.getJSON(ctx, rawURL, &resp); err != nil {
		return nil, err
	}

	var out []Venue
	for _, hit := range resp.Result.Hits.Hit {
		var info venueInfo
		if err := json.Unmarshal(hit.Info, &info); err != nil {
			continue
		}
		name := info.Venue
		if name == "" {
			name = info.Acronym
		}
		out = append(out, Venue{
			Rank: len(out) + 1,
			Name: name,
			Type: info.Type,
			URL:  info.URL,
		})
		if len(out) >= limit {
			break
		}
	}
	return out, nil
}

// ─── HTTP layer ──────────────────────────────────────────────────────────────

// get fetches a URL with pacing and retries.
func (c *Client) get(ctx context.Context, rawURL string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= c.retries; attempt++ {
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

func (c *Client) do(ctx context.Context, rawURL string) ([]byte, bool, error) {
	c.pace()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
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
	b, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, true, err
	}
	return b, false, nil
}

func (c *Client) pace() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.rate <= 0 {
		return
	}
	if wait := c.rate - time.Since(c.last); wait > 0 {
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

// getJSON fetches and JSON-decodes into v.
func (c *Client) getJSON(ctx context.Context, rawURL string, v any) error {
	body, err := c.get(ctx, rawURL)
	if err != nil {
		return err
	}
	trimmed := strings.TrimSpace(string(body))
	if trimmed == "null" {
		return ErrNotFound
	}
	if err := json.Unmarshal(body, v); err != nil {
		return fmt.Errorf("decode %s: %w", rawURL, err)
	}
	return nil
}
