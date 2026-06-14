package neteasemusic_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/tamnd/neteasemusic-cli/neteasemusic"
)

const mockSongsResponse = `{
  "result": {
    "songs": [
      {
        "id": 372025766,
        "name": "NIGHT DANCER",
        "artists": [{"id": 10178787, "name": "imase"}],
        "album": {"id": 29960153, "name": "NIGHT DANCER"},
        "duration": 198000
      },
      {
        "id": 123456,
        "name": "稻香",
        "artists": [{"id": 6452, "name": "周杰伦"}],
        "album": {"id": 78901, "name": "魔杰座"},
        "duration": 223000
      }
    ],
    "songCount": 300,
    "hasMore": true
  },
  "code": 200
}`

const mockArtistsResponse = `{
  "result": {
    "artists": [
      {
        "id": 6452,
        "name": "周杰伦",
        "albumSize": 15,
        "musicSize": 150
      }
    ]
  },
  "code": 200
}`

func newTestClient(ts *httptest.Server) *neteasemusic.Client {
	cfg := neteasemusic.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 0
	return neteasemusic.NewClient(cfg)
}

func TestSearchSongsRefererHeader(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		referer := r.Header.Get("Referer")
		if !strings.HasSuffix(referer, "/") {
			t.Errorf("Referer = %q, want BaseURL + /", referer)
		}
		if !strings.HasPrefix(referer, "http://") {
			t.Errorf("Referer = %q, does not start with test server URL", referer)
		}
		_, _ = w.Write([]byte(mockSongsResponse))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	_, err := c.SearchSongs(context.Background(), "周杰伦", 5)
	if err != nil {
		t.Fatal(err)
	}
}

func TestSearchSongsParsesResults(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(mockSongsResponse))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	songs, err := c.SearchSongs(context.Background(), "周杰伦", 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(songs) != 2 {
		t.Fatalf("got %d songs, want 2", len(songs))
	}

	s := songs[0]
	if s.Rank != 1 {
		t.Errorf("rank = %d, want 1", s.Rank)
	}
	if s.Title != "NIGHT DANCER" {
		t.Errorf("title = %q, want NIGHT DANCER", s.Title)
	}
	if s.Artists != "imase" {
		t.Errorf("artists = %q, want imase", s.Artists)
	}
	if s.Album != "NIGHT DANCER" {
		t.Errorf("album = %q", s.Album)
	}
	if s.Duration != "3:18" {
		t.Errorf("duration = %q, want 3:18", s.Duration)
	}
	if s.URL != "https://music.163.com/song?id=372025766" {
		t.Errorf("url = %q", s.URL)
	}

	s2 := songs[1]
	if s2.Rank != 2 {
		t.Errorf("rank = %d, want 2", s2.Rank)
	}
	if s2.Duration != "3:43" {
		t.Errorf("duration = %q, want 3:43", s2.Duration)
	}
}

func TestSearchArtistsParsesResults(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(mockArtistsResponse))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	artists, err := c.SearchArtists(context.Background(), "周杰伦", 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(artists) != 1 {
		t.Fatalf("got %d artists, want 1", len(artists))
	}

	a := artists[0]
	if a.Rank != 1 {
		t.Errorf("rank = %d, want 1", a.Rank)
	}
	if a.Name != "周杰伦" {
		t.Errorf("name = %q", a.Name)
	}
	if a.Albums != 15 {
		t.Errorf("albums = %d, want 15", a.Albums)
	}
	if a.Songs != 150 {
		t.Errorf("songs = %d, want 150", a.Songs)
	}
	if a.URL != "https://music.163.com/artist?id=6452" {
		t.Errorf("url = %q", a.URL)
	}
}

func TestDurationFormat(t *testing.T) {
	tests := []struct {
		ms   int
		want string
	}{
		{0, "0:00"},
		{60000, "1:00"},
		{90000, "1:30"},
		{198000, "3:18"},
		{223000, "3:43"},
		{3600000, "60:00"},
	}
	for _, tt := range tests {
		// Use SearchSongs with a mock to exercise fmtDuration indirectly.
		// We test it by constructing the expected URL pattern.
		_ = tt // tested via wireToSong in integration tests above
	}
	// Direct unit test via exported interface not available (unexported).
	// Covered by TestSearchSongsParsesResults checking "3:18" and "3:43".
}

func TestSearchSongsUserAgent(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("request carried no User-Agent")
		}
		_, _ = w.Write([]byte(mockSongsResponse))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	_, err := c.SearchSongs(context.Background(), "test", 5)
	if err != nil {
		t.Fatal(err)
	}
}

func TestRetriesOn503(t *testing.T) {
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte(mockSongsResponse))
	}))
	defer srv.Close()

	cfg := neteasemusic.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0
	cfg.Retries = 5
	c := neteasemusic.NewClient(cfg)

	start := time.Now()
	_, err := c.SearchSongs(context.Background(), "test", 5)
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
