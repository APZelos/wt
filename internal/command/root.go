package command

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/apzelos/zw"
	"github.com/spf13/cobra"
)

type WorktreeLister interface {
	ListWorktrees(ctx context.Context) ([]zw.Candidate, error)
}

type Matcher interface {
	Match(ctx context.Context, candidates []zw.Candidate, query string) ([]zw.Candidate, error)
}

type RootCommandDeps struct {
	WorktreeLister WorktreeLister
	Matcher        Matcher
}

func NewRootCommand(deps RootCommandDeps) (*cobra.Command, error) {
	if deps.WorktreeLister == nil {
		return nil, errors.New("worktree lister is required")
	}

	if deps.Matcher == nil {
		return nil, errors.New("matcher is required")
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

			query := normalizeRootQueryInput(args[0])
			if query == "" {
				return fmt.Errorf("query cannot be empty")
			}

			candidates, err := deps.WorktreeLister.ListWorktrees(cmd.Context())
			if err != nil {
				return err
			}

			matches, err := deps.Matcher.Match(cmd.Context(), candidates, query)
			if err != nil {
				return err
			}

			switch len(matches) {
			case 0:
				return fmt.Errorf("no worktree matches query %q", query)
			case 1:
				_, err = fmt.Fprintln(cmd.OutOrStdout(), matches[0].Target)
				return err
			default:
				return fmt.Errorf("multiple worktrees match query %q", query)
			}
		},
	}

	return rootCommand, nil
}

func normalizeRootQueryInput(input string) string {
	return strings.TrimSpace(input)
}
