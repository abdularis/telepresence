package cmd

import (
	"github.com/spf13/cobra"

	"github.com/telepresenceio/telepresence/v2/pkg/errcat"
)

func listNamespaces() *cobra.Command {
	cmd := &cobra.Command{
		Use:               "list-namespaces",
		Args:              cobra.NoArgs,
		Short:             "Show all namespaces",
		ValidArgsFunction: cobra.NoFileCompletions,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return errcat.User.New("list-namespaces is not supported in direct manager address mode (requires Kubernetes API access)")
		},
	}
	return cmd
}
