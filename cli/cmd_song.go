package cli

import (
	"github.com/spf13/cobra"
)

func (a *App) songCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "song <query>",
		Short: "Search NetEase Music for songs",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			n := a.effectiveLimit(10)
			query := args[0]
			a.progressf("searching songs for %q...", query)
			results, err := a.client.SearchSongs(cmd.Context(), query, n)
			if err != nil {
				return mapFetchErr(err)
			}
			return a.renderOrEmpty(results, len(results))
		},
	}
}
