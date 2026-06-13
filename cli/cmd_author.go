package cli

import (
	"github.com/spf13/cobra"
)

func (a *App) authorCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "author <query>",
		Short: "Search DBLP authors",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			n := a.effectiveLimit(20)
			a.progressf("searching authors for %q...", args[0])
			authors, err := a.client.SearchAuthors(cmd.Context(), args[0], n)
			if err != nil {
				return mapFetchErr(err)
			}
			return a.renderOrEmpty(authors, len(authors))
		},
	}
}
