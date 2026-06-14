package cli

import (
	"github.com/spf13/cobra"
)

func (a *App) artistCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "artist <query>",
		Short: "Search NetEase Music for artists",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			n := a.effectiveLimit(10)
			query := args[0]
			a.progressf("searching artists for %q...", query)
			results, err := a.client.SearchArtists(cmd.Context(), query, n)
			if err != nil {
				return mapFetchErr(err)
			}
			return a.renderOrEmpty(results, len(results))
		},
	}
}
