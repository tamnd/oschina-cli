package cli

import (
	"github.com/spf13/cobra"
)

func (a *App) translateCmd() *cobra.Command {
	var page, pageSize int
	cmd := &cobra.Command{
		Use:   "translate",
		Short: "List translated tech articles from OSChina",
		Long: `Fetch translated tech article listings from OSChina.

These are Chinese translations of English-language technical articles.
Results include title, author, summary, comment count, and published date.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			n := a.effectiveLimit(pageSize)
			a.progressf("fetching translated articles (page=%d, size=%d)...", page, n)
			items, err := a.client.Translate(cmd.Context(), page, n, 0)
			if err != nil {
				return mapFetchErr(err)
			}
			return a.renderOrEmpty(items, len(items))
		},
	}
	cmd.Flags().IntVar(&page, "page", 1, "page number (1-indexed)")
	cmd.Flags().IntVar(&pageSize, "page-size", 20, "items per page")
	return cmd
}
