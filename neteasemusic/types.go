package neteasemusic

import (
	"fmt"
	"strings"
)

// ─── wire types (unexported) ─────────────────────────────────────────────────

type wireSearchResponse struct {
	Result wireResult `json:"result"`
	Code   int        `json:"code"`
}

type wireResult struct {
	Songs     []wireSong     `json:"songs"`
	Artists   []wireArtist   `json:"artists"`
	Albums    []wireAlbum    `json:"albums"`
	Playlists []wirePlaylist `json:"playlists"`
}

type wireSong struct {
	ID       int64          `json:"id"`
	Name     string         `json:"name"`
	Artists  []wireArtistRef `json:"artists"`
	Album    wireAlbumRef   `json:"album"`
	Duration int            `json:"duration"` // milliseconds
}

type wireArtistRef struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type wireAlbumRef struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type wireArtist struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	AlbumSize int    `json:"albumSize"`
	MusicSize int    `json:"musicSize"`
}

type wireAlbum struct {
	ID          int64        `json:"id"`
	Name        string       `json:"name"`
	Size        int          `json:"size"`
	PublishTime int64        `json:"publishTime"` // ms epoch
	Artist      wireArtistRef `json:"artist"`
}

type wirePlaylist struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	TrackCount int    `json:"trackCount"`
	PlayCount  int64  `json:"playCount"`
	Creator    struct {
		Nickname string `json:"nickname"`
	} `json:"creator"`
}

// ─── domain types ────────────────────────────────────────────────────────────

// Song is the record emitted for song search results.
type Song struct {
	Rank     int    `json:"rank"`
	ID       int64  `json:"id"`
	Title    string `json:"title"`
	Artists  string `json:"artists"`
	Album    string `json:"album"`
	Duration string `json:"duration"` // "M:SS"
	URL      string `json:"url"`
}

// Artist is the record emitted for artist search results.
type Artist struct {
	Rank   int    `json:"rank"`
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Albums int    `json:"albums"`
	Songs  int    `json:"songs"`
	URL    string `json:"url"`
}

// Album is the record emitted for album search results.
type Album struct {
	Rank    int    `json:"rank"`
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Artist  string `json:"artist"`
	Tracks  int    `json:"tracks"`
	Year    string `json:"year"`
	URL     string `json:"url"`
}

// Playlist is the record emitted for playlist search results.
type Playlist struct {
	Rank    int    `json:"rank"`
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Creator string `json:"creator"`
	Tracks  int    `json:"tracks"`
	Plays   int64  `json:"plays"`
	URL     string `json:"url"`
}

// ─── helpers ─────────────────────────────────────────────────────────────────

// fmtDuration converts milliseconds to "M:SS".
func fmtDuration(ms int) string {
	sec := ms / 1000
	return fmt.Sprintf("%d:%02d", sec/60, sec%60)
}

func wireToSong(w wireSong, rank int) Song {
	var names []string
	for _, a := range w.Artists {
		if a.Name != "" {
			names = append(names, a.Name)
		}
	}
	return Song{
		Rank:     rank,
		ID:       w.ID,
		Title:    w.Name,
		Artists:  strings.Join(names, ", "),
		Album:    w.Album.Name,
		Duration: fmtDuration(w.Duration),
		URL:      fmt.Sprintf("https://music.163.com/song?id=%d", w.ID),
	}
}

func wireToArtist(w wireArtist, rank int) Artist {
	return Artist{
		Rank:   rank,
		ID:     w.ID,
		Name:   w.Name,
		Albums: w.AlbumSize,
		Songs:  w.MusicSize,
		URL:    fmt.Sprintf("https://music.163.com/artist?id=%d", w.ID),
	}
}

func wireToAlbum(w wireAlbum, rank int) Album {
	year := ""
	if w.PublishTime > 0 {
		// ms epoch → year
		year = fmt.Sprintf("%d", w.PublishTime/1000/60/60/24/365+1970)
	}
	return Album{
		Rank:   rank,
		ID:     w.ID,
		Name:   w.Name,
		Artist: w.Artist.Name,
		Tracks: w.Size,
		Year:   year,
		URL:    fmt.Sprintf("https://music.163.com/album?id=%d", w.ID),
	}
}

func wireToPlaylist(w wirePlaylist, rank int) Playlist {
	return Playlist{
		Rank:    rank,
		ID:      w.ID,
		Name:    w.Name,
		Creator: w.Creator.Nickname,
		Tracks:  w.TrackCount,
		Plays:   w.PlayCount,
		URL:     fmt.Sprintf("https://music.163.com/playlist?id=%d", w.ID),
	}
}
