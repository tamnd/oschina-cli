package cli

import (
	"github.com/spf13/cobra"
)

func (a *App) blogCmd() *cobra.Command {
	var page, pageSize int
	cmd := &cobra.Command{
		Use:   "blog",
		Short: "List blog posts from OSChina",
		Long: `Fetch blog article listings from OSChina.

Results include post title, author, view count, comment count, and published date.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			n := a.effectiveLimit(pageSize)
			a.progressf("fetching blog posts (page=%d, size=%d)...", page, n)
			items, err := a.client.Blog(cmd.Context(), page, n, 0)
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
