package cli

import (
	"github.com/spf13/cobra"
)

func (a *App) projectsCmd() *cobra.Command {
	var lang, page, pageSize int
	cmd := &cobra.Command{
		Use:   "projects",
		Short: "List open-source projects from OSChina",
		Long: `Fetch open-source project listings from the OSChina project directory.

Use --lang to filter by programming language ID (0 = all). Results include
project name, description, language, license, git URL, and star/fork counts.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			n := a.effectiveLimit(pageSize)
			a.progressf("fetching projects (lang=%d, page=%d, size=%d)...", lang, page, n)
			items, err := a.client.Projects(cmd.Context(), lang, page, n, 0)
			if err != nil {
				return mapFetchErr(err)
			}
			return a.renderOrEmpty(items, len(items))
		},
	}
	cmd.Flags().IntVar(&lang, "lang", 0, "language filter ID (0 = all)")
	cmd.Flags().IntVar(&page, "page", 1, "page number (1-indexed)")
	cmd.Flags().IntVar(&pageSize, "page-size", 20, "items per page")
	return cmd
}
