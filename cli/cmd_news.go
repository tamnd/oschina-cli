package cli

import (
	"github.com/spf13/cobra"
)

// newsCmd returns the news subcommand.
func (a *App) newsCmd() *cobra.Command {
	var newsType string
	var page, pageSize int

	cmd := &cobra.Command{
		Use:   "news",
		Short: "List OSChina open-source news",
		Long: `Fetch OSChina open-source news articles.

Use --type to switch between the latest news feed and the hot/popular feed.
Results are paginated; use --page to advance through pages and --page-size to
control how many items are returned per page.`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			n := a.effectiveLimit(pageSize)
			a.progressf("fetching %s news (page %d, size %d)...", newsType, page, n)
			items, err := a.client.News(cmd.Context(), newsType, page, n, 0)
			if err != nil {
				return mapFetchErr(err)
			}
			return a.renderOrEmpty(items, len(items))
		},
	}

	cmd.Flags().StringVar(&newsType, "type", "latest", "news feed type: latest or top")
	cmd.Flags().IntVar(&page, "page", 1, "page number (1-indexed)")
	cmd.Flags().IntVar(&pageSize, "page-size", 20, "items per page")
	return cmd
}
