package git

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
)

const gitMetadataName = ".git"

var (
	ErrWorktreeRootNotFound        = errors.New("worktree root not found")
	ErrRootResolverRunnerRequired  = errors.New("runner is required")
	ErrRootResolverContextRequired = errors.New("context is required")
	ErrCommonGitDirectoryMalformed = errors.New("common git directory does not end with .git")
)

type RootResolver struct {
	runner Runner
}

type RootResolverDeps struct {
	Runner Runner
}

func NewRootResolver(deps RootResolverDeps) (*RootResolver, error) {
	if deps.Runner == nil {
		return nil, ErrRootResolverRunnerRequired
	}

	return &RootResolver{runner: deps.Runner}, nil
}

func (resolver *RootResolver) FindWorktreeRoot(ctx context.Context, startDirectory string) (string, error) {
	worktreeRoot, err := resolver.gitRevParse(ctx, startDirectory, "--show-toplevel")
	if err != nil {
		if isNotAGitRepositoryError(err) {
			return "", ErrWorktreeRootNotFound
		}

		return "", fmt.Errorf("git rev-parse --show-toplevel: %w", err)
	}

	return filepath.Clean(worktreeRoot), nil
}

func (resolver *RootResolver) FindPrimaryWorktreeRoot(ctx context.Context, worktreeRoot string) (string, error) {
	commonGitDirectoryPath, err := resolver.gitRevParse(ctx, worktreeRoot, "--git-common-dir")
	if err != nil {
		return "", fmt.Errorf("git rev-parse --git-common-dir: %w", err)
	}

	if !filepath.IsAbs(commonGitDirectoryPath) {
		commonGitDirectoryPath = filepath.Join(worktreeRoot, commonGitDirectoryPath)
	}
	commonGitDirectoryPath = filepath.Clean(commonGitDirectoryPath)

	if filepath.Base(commonGitDirectoryPath) != gitMetadataName {
		return "", fmt.Errorf("%w: %q", ErrCommonGitDirectoryMalformed, commonGitDirectoryPath)
	}

	return filepath.Dir(commonGitDirectoryPath), nil
}

func (resolver *RootResolver) gitRevParse(ctx context.Context, directory string, arguments ...string) (string, error) {
	if ctx == nil {
		return "", ErrRootResolverContextRequired
	}

	commandArguments := append([]string{"-C", directory, "rev-parse"}, arguments...)
	stdout, _, err := resolver.runner.Run(ctx, commandArguments...)
	if err != nil {
		return "", fmt.Errorf("run git %s: %w", strings.Join(commandArguments, " "), err)
	}

	return strings.TrimSpace(string(stdout)), nil
}

func isNotAGitRepositoryError(err error) bool {
	var commandErr *CommandError
	if errors.As(err, &commandErr) {
		stderr := strings.ToLower(strings.TrimSpace(string(commandErr.Stderr)))
		if strings.Contains(stderr, "not a git repository") {
			return true
		}
	}

	errorMessage := strings.ToLower(strings.TrimSpace(err.Error()))
	return strings.Contains(errorMessage, "not a git repository")
}
