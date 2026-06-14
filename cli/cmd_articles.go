package cli

import (
	"github.com/spf13/cobra"
)

func (a *App) articlesCmd() *cobra.Command {
	var journal string
	var year, volume, issue int
	cmd := &cobra.Command{
		Use:   "articles",
		Short: "List articles in a journal issue",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			articles, err := a.client.Articles(cmd.Context(), journal, year, volume, issue)
			if err != nil {
				return mapFetchErr(err)
			}
			if a.limit > 0 && len(articles) > a.limit {
				articles = articles[:a.limit]
			}
			return a.renderOrEmpty(articles, len(articles))
		},
	}
	cmd.Flags().StringVarP(&journal, "journal", "j", "mzm", "journal ID (e.g. mzm, rm, faa)")
	cmd.Flags().IntVarP(&year, "year", "y", 0, "4-digit year (e.g. 2024)")
	cmd.Flags().IntVarP(&volume, "volume", "v", 0, "volume number")
	cmd.Flags().IntVarP(&issue, "issue", "i", 0, "issue number")
	_ = cmd.MarkFlagRequired("year")
	_ = cmd.MarkFlagRequired("volume")
	_ = cmd.MarkFlagRequired("issue")
	return cmd
}
