package main

import (
	"context"
	"fmt"

	"github.com/apzelos/wt/internal/command"
	"github.com/apzelos/wt/internal/config"
	"github.com/apzelos/wt/internal/git"
	"github.com/apzelos/wt/internal/match"
	"github.com/apzelos/wt/internal/prompt"
	"github.com/spf13/cobra"
)

const (
	createFlagName  = "create"
	createFlagShort = "c"
)

func buildCLI() (*cobra.Command, error) {
	rt := NewRuntime()

	rootCommand, err := newRootCommand(func(ctx context.Context, cmd *cobra.Command, queryInput string) (string, error) {
		createMode, err := cmd.Flags().GetBool(createFlagName)
		if err != nil {
			return "", fmt.Errorf("read %q flag: %w", createFlagName, err)
		}

		runtimeConfig, err := rt.Config(ctx, cmd)
		if err != nil {
			return "", fmt.Errorf("resolve runtime config: %w", err)
		}

		runtimeLogger, err := buildRuntimeLogger(runtimeConfig)
		if err != nil {
			return "", fmt.Errorf("build runtime logger: %w", err)
		}

		gitClient, err := git.New(
			git.Deps{Runner: &git.ExecRunner{}, Logger: runtimeLogger},
			git.Options{
				SiblingFormat: runtimeConfig.Worktree.SiblingFormat,
				SubdirDir:     runtimeConfig.Worktree.SubdirDir,
				Slugify:       runtimeConfig.Worktree.Slugify,
			},
		)
		if err != nil {
			return "", fmt.Errorf("create git client: %w", err)
		}

		genericPrompter, err := prompt.New(prompt.Deps{Input: cmd.InOrStdin(), Output: cmd.ErrOrStderr()})
		if err != nil {
			return "", fmt.Errorf("create generic prompter: %w", err)
		}

		candidateListers := []command.CandidateLister{
			gitClient.ListWorktrees,
			gitClient.ListLocalBranches,
			gitClient.ListRemoteBranches,
		}

		if createMode {
			exactMatcher, err := match.NewExactMatcher(match.ExactMatcherDeps{Logger: runtimeLogger})
			if err != nil {
				return "", fmt.Errorf("create exact matcher: %w", err)
			}

			handler, err := command.NewRootCreateHandler(command.RootCreateHandlerDeps{
				CandidateListers:        candidateListers,
				ExactMatcher:            exactMatcher,
				Prompter:                genericPrompter,
				WorktreeCreator:         gitClient,
				WorktreeLayoutPersister: rt,
				WorktreeLayout:          runtimeConfig.Worktree.Layout,
			})
			if err != nil {
				return "", fmt.Errorf("create root create handler: %w", err)
			}

			return handler.Handle(ctx, queryInput)
		}

		runtimeMatcher, err := buildRuntimeMatcher(runtimeConfig, runtimeLogger)
		if err != nil {
			return "", fmt.Errorf("build runtime matcher: %w", err)
		}

		handler, err := command.NewRootHandler(command.RootHandlerDeps{
			CandidateListers:        candidateListers,
			Matcher:                 runtimeMatcher,
			Prompter:                genericPrompter,
			WorktreeCreator:         gitClient,
			WorktreeLayoutPersister: rt,
			WorktreeLayout:          runtimeConfig.Worktree.Layout,
		})
		if err != nil {
			return "", fmt.Errorf("create root handler: %w", err)
		}

		return handler.Handle(ctx, queryInput)
	})
	if err != nil {
		return nil, fmt.Errorf("create root command: %w", err)
	}

	rootCommand.PersistentFlags().Bool(debugFlagName, false, "Enable debug logging")
	rootCommand.PersistentFlags().String(matchStrategyFlagName, string(config.MatchStrategyHybrid), "Match strategy override (exact|hybrid|fuzzy)")
	rootCommand.Flags().BoolP(createFlagName, createFlagShort, false, "Navigate exact match, otherwise create a new worktree")

	initCommand, err := newInitCommand(func(cmd *cobra.Command, shellInput string) error {
		runtimeLogger, err := rt.Logger(cmd)
		if err != nil {
			return err
		}

		handler, err := command.NewInitHandler(command.InitHandlerDeps{Logger: runtimeLogger})
		if err != nil {
			return fmt.Errorf("create init handler: %w", err)
		}

		return handler.Handle(cmd.OutOrStdout(), shellInput)
	})
	if err != nil {
		return nil, fmt.Errorf("create init command: %w", err)
	}

	versionCommand, err := newVersionCommand(func(cmd *cobra.Command) error {
		runtimeLogger, err := rt.Logger(cmd)
		if err != nil {
			return err
		}

		handler, err := command.NewVersionHandler(command.VersionHandlerDeps{Logger: runtimeLogger})
		if err != nil {
			return fmt.Errorf("create version handler: %w", err)
		}

		return handler.Handle(cmd.OutOrStdout())
	})
	if err != nil {
		return nil, fmt.Errorf("create version command: %w", err)
	}

	configCommand, err := newConfigCommand(func(cmd *cobra.Command) error {
		runtimeConfig, err := rt.Config(cmd.Context(), cmd)
		if err != nil {
			return fmt.Errorf("resolve runtime config: %w", err)
		}

		runtimeLogger, err := buildRuntimeLogger(runtimeConfig)
		if err != nil {
			return fmt.Errorf("build runtime logger: %w", err)
		}

		handler, err := command.NewConfigHandler(command.ConfigHandlerDeps{Logger: runtimeLogger})
		if err != nil {
			return fmt.Errorf("create config handler: %w", err)
		}

		return handler.Handle(cmd.OutOrStdout(), runtimeConfig)
	})
	if err != nil {
		return nil, fmt.Errorf("create config command: %w", err)
	}

	rootCommand.AddCommand(initCommand)
	rootCommand.AddCommand(versionCommand)
	rootCommand.AddCommand(configCommand)

	return rootCommand, nil
}
