package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/spf13/cobra"
)

type rootCommandHandler func(ctx context.Context, cmd *cobra.Command, queryInput string) (string, error)

func newRootCommand(handle rootCommandHandler) (*cobra.Command, error) {
	if handle == nil {
		return nil, errors.New("root handler is required")
	}

	rootCommand := &cobra.Command{
		Use:           "zw [query]",
		Short:         "This is zw",
		Args:          cobra.MaximumNArgs(1),
		SilenceErrors: true,
		SilenceUsage:  true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return cmd.Help()
			}

			target, err := handle(cmd.Context(), cmd, args[0])
			if err != nil {
				return err
			}

			_, err = fmt.Fprintln(cmd.OutOrStdout(), target)
			return err
		},
	}

	return rootCommand, nil
}
