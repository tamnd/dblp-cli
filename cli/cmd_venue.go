package cli

import (
	"github.com/spf13/cobra"
)

func (a *App) venueCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "venue <query>",
		Short: "Search DBLP venues (conferences and journals)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			n := a.effectiveLimit(20)
			a.progressf("searching venues for %q...", args[0])
			venues, err := a.client.SearchVenues(cmd.Context(), args[0], n)
			if err != nil {
				return mapFetchErr(err)
			}
			return a.renderOrEmpty(venues, len(venues))
		},
	}
}
