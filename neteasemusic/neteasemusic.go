// Package neteasemusic is the library behind the neteasemusic command: the HTTP
// client, request shaping, and the typed data models for NetEase Cloud Music
// (网易云音乐).
//
// The client calls the public search API at https://music.163.com/api/search/get.
// No authentication is required. It sets a real User-Agent, the required Referer
// header, paces requests, and retries transient 429/5xx errors with exponential
// backoff.
package neteasemusic

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sync"
	"time"
)

// Config holds constructor parameters.
type Config struct {
	BaseURL   string
	UserAgent string
	Rate      time.Duration
	Timeout   time.Duration
	Retries   int
}

// DefaultConfig returns sensible defaults.
func DefaultConfig() Config {
	return Config{
		BaseURL:   "https://music.163.com",
		UserAgent: "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
		Rate:      500 * time.Millisecond,
		Timeout:   30 * time.Second,
		Retries:   3,
	}
}

// Client talks to the NetEase Music search API.
type Client struct {
	cfg        Config
	httpClient *http.Client
	mu         sync.Mutex
	last       time.Time
}

// NewClient returns a Client with the given config.
func NewClient(cfg Config) *Client {
	return &Client{
		cfg:        cfg,
		httpClient: &http.Client{Timeout: cfg.Timeout},
	}
}

// searchURL builds the search API URL.
func (c *Client) searchURL(query string, searchType, limit int) string {
	v := url.Values{}
	v.Set("s", query)
	v.Set("type", fmt.Sprintf("%d", searchType))
	v.Set("limit", fmt.Sprintf("%d", limit))
	v.Set("offset", "0")
	return c.cfg.BaseURL + "/api/search/get?" + v.Encode()
}

// get fetches a URL with the required headers, pacing, and retries.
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
		b, retry, err := c.do(ctx, rawURL)
		if err == nil {
			return b, nil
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
	req.Header.Set("User-Agent", c.cfg.UserAgent)
	req.Header.Set("Referer", c.cfg.BaseURL+"/")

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

// SearchSongs searches for songs matching query. type=1.
func (c *Client) SearchSongs(ctx context.Context, query string, limit int) ([]Song, error) {
	raw, err := c.get(ctx, c.searchURL(query, 1, limit))
	if err != nil {
		return nil, err
	}
	var resp wireSearchResponse
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, fmt.Errorf("decode songs: %w", err)
	}
	out := make([]Song, 0, len(resp.Result.Songs))
	for i, s := range resp.Result.Songs {
		out = append(out, wireToSong(s, i+1))
	}
	return out, nil
}

// SearchArtists searches for artists matching query. type=100.
func (c *Client) SearchArtists(ctx context.Context, query string, limit int) ([]Artist, error) {
	raw, err := c.get(ctx, c.searchURL(query, 100, limit))
	if err != nil {
		return nil, err
	}
	var resp wireSearchResponse
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, fmt.Errorf("decode artists: %w", err)
	}
	out := make([]Artist, 0, len(resp.Result.Artists))
	for i, a := range resp.Result.Artists {
		out = append(out, wireToArtist(a, i+1))
	}
	return out, nil
}

// SearchAlbums searches for albums matching query. type=10.
func (c *Client) SearchAlbums(ctx context.Context, query string, limit int) ([]Album, error) {
	raw, err := c.get(ctx, c.searchURL(query, 10, limit))
	if err != nil {
		return nil, err
	}
	var resp wireSearchResponse
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, fmt.Errorf("decode albums: %w", err)
	}
	out := make([]Album, 0, len(resp.Result.Albums))
	for i, a := range resp.Result.Albums {
		out = append(out, wireToAlbum(a, i+1))
	}
	return out, nil
}

// SearchPlaylists searches for playlists matching query. type=1000.
func (c *Client) SearchPlaylists(ctx context.Context, query string, limit int) ([]Playlist, error) {
	raw, err := c.get(ctx, c.searchURL(query, 1000, limit))
	if err != nil {
		return nil, err
	}
	var resp wireSearchResponse
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, fmt.Errorf("decode playlists: %w", err)
	}
	out := make([]Playlist, 0, len(resp.Result.Playlists))
	for i, p := range resp.Result.Playlists {
		out = append(out, wireToPlaylist(p, i+1))
	}
	return out, nil
}

// Search dispatches to the right search method by type string.
// Supported types: "song", "artist", "album", "playlist".
func (c *Client) Search(ctx context.Context, query, searchType string, limit int) (any, error) {
	switch searchType {
	case "song", "":
		return c.SearchSongs(ctx, query, limit)
	case "artist":
		return c.SearchArtists(ctx, query, limit)
	case "album":
		return c.SearchAlbums(ctx, query, limit)
	case "playlist":
		return c.SearchPlaylists(ctx, query, limit)
	default:
		return nil, fmt.Errorf("unknown search type %q; use song, artist, album, or playlist", searchType)
	}
}
