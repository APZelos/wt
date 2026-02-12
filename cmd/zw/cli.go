package main

import (
	"fmt"

	"github.com/apzelos/zw/internal/command"
	"github.com/apzelos/zw/internal/git"
	"github.com/apzelos/zw/internal/match"
	"github.com/spf13/cobra"
)

func buildCLI() (*cobra.Command, error) {
	gitClient, err := git.New(git.Deps{Runner: &git.ExecRunner{}})
	if err != nil {
		return nil, fmt.Errorf("create git client: %w", err)
	}

	rootCommand, err := command.NewRootCommand(command.RootCommandDeps{
		WorktreeLister: gitClient,
		Matcher:        match.NewExactMatcher(),
	})
	if err != nil {
		return nil, fmt.Errorf("create root command: %w", err)
	}

	rootCommand.AddCommand(command.NewInitCommand())
	rootCommand.AddCommand(command.NewVersionCommand())

	return rootCommand, nil
}
