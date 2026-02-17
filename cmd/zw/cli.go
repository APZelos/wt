package main

import (
	"context"
	"fmt"

	"github.com/apzelos/zw/internal/command"
	"github.com/apzelos/zw/internal/git"
	"github.com/apzelos/zw/internal/match"
	"github.com/spf13/cobra"
)

func buildCLI() (*cobra.Command, error) {
	rt := NewRuntime()

	rootCommand, err := newRootCommand(func(ctx context.Context, cmd *cobra.Command, queryInput string) (string, error) {
		runtimeLogger, err := rt.Logger(cmd)
		if err != nil {
			return "", err
		}

		gitClient, err := git.New(git.Deps{Runner: &git.ExecRunner{}, Logger: runtimeLogger})
		if err != nil {
			return "", fmt.Errorf("create git client: %w", err)
		}

		hybridMatcher, err := match.NewHybridMatcher(match.HybridMatcherDeps{
			ExactMatcher: match.NewExactMatcher(),
			FuzzyMatcher: match.NewFuzzyMatcher(),
			Logger:       runtimeLogger,
		})
		if err != nil {
			return "", fmt.Errorf("create hybrid matcher: %w", err)
		}

		handler, err := command.NewRootHandler(command.RootHandlerDeps{
			WorktreeLister: gitClient,
			Matcher:        hybridMatcher,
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
		runtimeConfig, err := rt.Config(cmd)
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
