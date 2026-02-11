package command

import (
	"github.com/spf13/cobra"
)

var root = &cobra.Command{
	Use:           "zw [query]",
	Short:         "This is zw",
	Args:          cobra.MaximumNArgs(1),
	SilenceErrors: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 {
			return cmd.Help()
		}

		return nil
	},
}

func Execute() error {
	return root.Execute()
}
