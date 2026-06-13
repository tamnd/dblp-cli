package cli

import (
	"github.com/spf13/cobra"
	"github.com/tamnd/dblp-cli/dblp"
)

// topVenues is the curated list of top computer science venues.
var topVenues = []dblp.Venue{
	{Rank: 1, Name: "NeurIPS", Type: "Conference", URL: "https://dblp.org/db/conf/nips/"},
	{Rank: 2, Name: "ICML", Type: "Conference", URL: "https://dblp.org/db/conf/icml/"},
	{Rank: 3, Name: "ICLR", Type: "Conference", URL: "https://dblp.org/db/conf/iclr/"},
	{Rank: 4, Name: "CVPR", Type: "Conference", URL: "https://dblp.org/db/conf/cvpr/"},
	{Rank: 5, Name: "ACL", Type: "Conference", URL: "https://dblp.org/db/conf/acl/"},
	{Rank: 6, Name: "AAAI", Type: "Conference", URL: "https://dblp.org/db/conf/aaai/"},
	{Rank: 7, Name: "ICCV", Type: "Conference", URL: "https://dblp.org/db/conf/iccv/"},
	{Rank: 8, Name: "ECCV", Type: "Conference", URL: "https://dblp.org/db/conf/eccv/"},
	{Rank: 9, Name: "EMNLP", Type: "Conference", URL: "https://dblp.org/db/conf/emnlp/"},
	{Rank: 10, Name: "NAACL", Type: "Conference", URL: "https://dblp.org/db/conf/naacl/"},
	{Rank: 11, Name: "SIGKDD", Type: "Conference", URL: "https://dblp.org/db/conf/kdd/"},
	{Rank: 12, Name: "WWW", Type: "Conference", URL: "https://dblp.org/db/conf/www/"},
	{Rank: 13, Name: "SIGMOD", Type: "Conference", URL: "https://dblp.org/db/conf/sigmod/"},
	{Rank: 14, Name: "VLDB", Type: "Conference", URL: "https://dblp.org/db/conf/vldb/"},
	{Rank: 15, Name: "OSDI", Type: "Conference", URL: "https://dblp.org/db/conf/osdi/"},
	{Rank: 16, Name: "SOSP", Type: "Conference", URL: "https://dblp.org/db/conf/sosp/"},
	{Rank: 17, Name: "NSDI", Type: "Conference", URL: "https://dblp.org/db/conf/nsdi/"},
	{Rank: 18, Name: "SIGCOMM", Type: "Conference", URL: "https://dblp.org/db/conf/sigcomm/"},
	{Rank: 19, Name: "PLDI", Type: "Conference", URL: "https://dblp.org/db/conf/pldi/"},
	{Rank: 20, Name: "POPL", Type: "Conference", URL: "https://dblp.org/db/conf/popl/"},
	{Rank: 21, Name: "ICSE", Type: "Conference", URL: "https://dblp.org/db/conf/icse/"},
	{Rank: 22, Name: "FSE", Type: "Conference", URL: "https://dblp.org/db/conf/sigsoft/"},
	{Rank: 23, Name: "IEEE S&P", Type: "Conference", URL: "https://dblp.org/db/conf/sp/"},
	{Rank: 24, Name: "CCS", Type: "Conference", URL: "https://dblp.org/db/conf/ccs/"},
	{Rank: 25, Name: "USENIX Security", Type: "Conference", URL: "https://dblp.org/db/conf/uss/"},
	{Rank: 26, Name: "STOC", Type: "Conference", URL: "https://dblp.org/db/conf/stoc/"},
	{Rank: 27, Name: "FOCS", Type: "Conference", URL: "https://dblp.org/db/conf/focs/"},
	{Rank: 28, Name: "SODA", Type: "Conference", URL: "https://dblp.org/db/conf/soda/"},
	{Rank: 29, Name: "JACM", Type: "Journal", URL: "https://dblp.org/db/journals/jacm/"},
	{Rank: 30, Name: "CACM", Type: "Journal", URL: "https://dblp.org/db/journals/cacm/"},
}

func (a *App) topCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "top",
		Short: "List top computer science venues",
		RunE: func(cmd *cobra.Command, _ []string) error {
			n := a.effectiveLimit(len(topVenues))
			venues := topVenues
			if n < len(venues) {
				venues = venues[:n]
			}
			return a.renderOrEmpty(venues, len(venues))
		},
	}
}
