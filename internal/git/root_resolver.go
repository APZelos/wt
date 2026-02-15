package git

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
)

const gitMetadataName = ".git"

var ErrWorktreeRootNotFound = errors.New("worktree root not found")

type RootResolver struct {
	runner Runner
}

type RootResolverDeps struct {
	Runner Runner
}

func NewRootResolver(deps RootResolverDeps) (*RootResolver, error) {
	if deps.Runner == nil {
		return nil, errors.New("runner is required")
	}

	return &RootResolver{runner: deps.Runner}, nil
}

func (resolver *RootResolver) FindWorktreeRoot(startDirectory string) (string, error) {
	worktreeRoot, err := resolver.gitRevParse(startDirectory, "--show-toplevel")
	if err != nil {
		if isNotAGitRepositoryError(err) {
			return "", ErrWorktreeRootNotFound
		}

		return "", fmt.Errorf("git rev-parse --show-toplevel: %w", err)
	}

	return filepath.Clean(worktreeRoot), nil
}

func (resolver *RootResolver) FindPrimaryWorktreeRoot(worktreeRoot string) (string, bool) {
	commonGitDirectoryPath, err := resolver.gitRevParse(worktreeRoot, "--git-common-dir")
	if err != nil {
		return "", false
	}

	if !filepath.IsAbs(commonGitDirectoryPath) {
		commonGitDirectoryPath = filepath.Join(worktreeRoot, commonGitDirectoryPath)
	}
	commonGitDirectoryPath = filepath.Clean(commonGitDirectoryPath)

	if filepath.Base(commonGitDirectoryPath) != gitMetadataName {
		return "", false
	}

	return filepath.Dir(commonGitDirectoryPath), true
}

func (resolver *RootResolver) gitRevParse(directory string, arguments ...string) (string, error) {
	commandArguments := append([]string{"-C", directory, "rev-parse"}, arguments...)
	stdout, _, err := resolver.runner.Run(context.Background(), commandArguments...)
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(string(stdout)), nil
}

func isNotAGitRepositoryError(err error) bool {
	var commandError *CommandError
	if errors.As(err, &commandError) {
		stderr := strings.ToLower(strings.TrimSpace(string(commandError.Stderr)))
		if strings.Contains(stderr, "not a git repository") {
			return true
		}
	}

	errorMessage := strings.ToLower(strings.TrimSpace(err.Error()))
	return strings.Contains(errorMessage, "not a git repository")
}
