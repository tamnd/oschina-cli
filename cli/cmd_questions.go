package cli

import (
	"github.com/spf13/cobra"
)

func (a *App) questionsCmd() *cobra.Command {
	var page, pageSize int
	cmd := &cobra.Command{
		Use:   "questions",
		Short: "List Q&A questions from OSChina",
		Long: `Fetch Q&A question listings from OSChina.

Results include question title, author, view count, answer count, solved status,
and published date.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			n := a.effectiveLimit(pageSize)
			a.progressf("fetching questions (page=%d, size=%d)...", page, n)
			items, err := a.client.Questions(cmd.Context(), page, n, 0)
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
