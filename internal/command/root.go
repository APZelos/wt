package command

import (
	"context"
	"fmt"
	"strings"

	"github.com/apzelos/zw"
	"github.com/apzelos/zw/internal/git"
	"github.com/apzelos/zw/internal/match"
	"github.com/spf13/cobra"
)

type WorktreeLister interface {
	ListWorktrees(ctx context.Context) ([]zw.Candidate, error)
}

type Matcher interface {
	Match(ctx context.Context, candidates []zw.Candidate, query string) ([]zw.Candidate, error)
}

type RootConfig struct {
	worktreeLister WorktreeLister
	matcher        Matcher
}

type RootOption func(*RootConfig)

func NewRootCommand(opts ...RootOption) *cobra.Command {
	config := &RootConfig{}
	for _, opt := range opts {
		if opt == nil {
			continue
		}

		opt(config)
	}

	if config.worktreeLister == nil {
		config.worktreeLister = git.New()
	}

	if config.matcher == nil {
		config.matcher = match.NewExactMatcher()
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

			candidates, err := config.worktreeLister.ListWorktrees(cmd.Context())
			if err != nil {
				return err
			}

			matches, err := config.matcher.Match(cmd.Context(), candidates, query)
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

	rootCommand.AddCommand(NewInitCommand())
	rootCommand.AddCommand(NewVersionCommand())

	return rootCommand
}

func WithWorktreeLister(worktreeLister WorktreeLister) RootOption {
	return func(config *RootConfig) {
		config.worktreeLister = worktreeLister
	}
}

func WithMatcher(matcher Matcher) RootOption {
	return func(config *RootConfig) {
		config.matcher = matcher
	}
}

func normalizeRootQueryInput(input string) string {
	return strings.TrimSpace(input)
}

func Execute() error {
	return NewRootCommand().Execute()
}
