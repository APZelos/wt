package main

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

type rootCommandHandler func(ctx context.Context, cmd *cobra.Command, queryInput string) (string, error)

var ErrRootHandlerRequired = errors.New("root handler is required")

func newRootCommand(handle rootCommandHandler) (*cobra.Command, error) {
	if handle == nil {
		return nil, ErrRootHandlerRequired
	}

	rootCommand := &cobra.Command{
		Use:   "wt [query]",
		Short: "This is wt",
		Long: strings.TrimSpace(`Resolve a worktree target by query.

When the query matches a subcommand name, use -- to force query mode.

Examples:
  wt -- version
  wt -- config`),
		Example: strings.TrimSpace(`wt my-feature
wt -- version
wt -- config`),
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
			if err != nil {
				return fmt.Errorf("write resolved target output: %w", err)
			}

			return nil
		},
	}

	return rootCommand, nil
}
