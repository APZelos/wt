package git

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

var (
	ErrCurrentBranchDetachedHead = errors.New("current branch is unavailable in detached HEAD")
	ErrCurrentBranchRequired     = errors.New("current branch is required")
)

func (client *Client) CurrentBranch(ctx context.Context) (string, error) {
	commandArguments := []string{"symbolic-ref", "--quiet", "--short", "HEAD"}
	commandSummary := strings.Join(commandArguments, " ")

	client.logger.Debug("running git command: git %s", commandSummary)

	stdout, stderr, err := client.runner.Run(ctx, commandArguments...)

	stderrOutput := strings.TrimSpace(string(stderr))
	if stderrOutput != "" {
		client.logger.Debug("git symbolic-ref stderr: %s", stderrOutput)
	}

	if err != nil {
		if isDetachedHeadSymbolicRefError(err) {
			return "", ErrCurrentBranchDetachedHead
		}

		client.logger.Error("git command failed: git %s: %v", commandSummary, err)
		return "", fmt.Errorf("run git %s: %w", commandSummary, err)
	}

	branchName := normalizeBranchName(string(stdout))
	if branchName == "" {
		return "", ErrCurrentBranchRequired
	}

	client.logger.Debug("resolved current branch %q", branchName)

	return branchName, nil
}

func isDetachedHeadSymbolicRefError(err error) bool {
	var commandErr *CommandError
	if !errors.As(err, &commandErr) {
		return false
	}

	return commandErr.ExitCode == 1
}
