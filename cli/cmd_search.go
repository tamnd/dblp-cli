package cli

import (
	"github.com/spf13/cobra"
)

func (a *App) searchCmd() *cobra.Command {
	var year string
	cmd := &cobra.Command{
		Use:   "search <query>",
		Short: "Search DBLP publications",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			n := a.effectiveLimit(20)
			a.progressf("searching publications for %q...", args[0])
			pubs, err := a.client.SearchPublications(cmd.Context(), args[0], n, year)
			if err != nil {
				return mapFetchErr(err)
			}
			return a.renderOrEmpty(pubs, len(pubs))
		},
	}
	cmd.Flags().StringVar(&year, "year", "", "filter results to this publication year")
	return cmd
}
