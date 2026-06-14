package cli

import (
	"github.com/spf13/cobra"
)

func (a *App) searchCmd() *cobra.Command {
	var searchType string

	cmd := &cobra.Command{
		Use:   "search <query>",
		Short: "Search NetEase Music for songs, artists, albums, or playlists",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			n := a.effectiveLimit(10)
			query := args[0]
			a.progressf("searching %s for %q...", searchType, query)

			switch searchType {
			case "artist":
				results, err := a.client.SearchArtists(cmd.Context(), query, n)
				if err != nil {
					return mapFetchErr(err)
				}
				return a.renderOrEmpty(results, len(results))
			case "album":
				results, err := a.client.SearchAlbums(cmd.Context(), query, n)
				if err != nil {
					return mapFetchErr(err)
				}
				return a.renderOrEmpty(results, len(results))
			case "playlist":
				results, err := a.client.SearchPlaylists(cmd.Context(), query, n)
				if err != nil {
					return mapFetchErr(err)
				}
				return a.renderOrEmpty(results, len(results))
			default:
				results, err := a.client.SearchSongs(cmd.Context(), query, n)
				if err != nil {
					return mapFetchErr(err)
				}
				return a.renderOrEmpty(results, len(results))
			}
		},
	}

	cmd.Flags().StringVar(&searchType, "type", "song", "search type: song|artist|album|playlist")
	return cmd
}
