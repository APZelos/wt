package git

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/apzelos/zw"
)

var (
	ErrMalformedWorktreePorcelain = errors.New("malformed git worktree porcelain output")
)

func (client *Client) ListWorktrees(ctx context.Context) ([]zw.Candidate, error) {
	commandArgs := []string{"worktree", "list", "--porcelain"}
	commandSummary := strings.Join(commandArgs, " ")

	client.logger.Debug("running git command: git %s", commandSummary)

	stdout, stderr, err := client.runner.Run(ctx, commandArgs...)

	stderrOutput := strings.TrimSpace(string(stderr))
	if stderrOutput != "" {
		client.logger.Debug("git worktree stderr: %s", stderrOutput)
	}

	if err != nil {
		client.logger.Error("git command failed: git %s: %v", commandSummary, err)
		return nil, err
	}

	worktreeList, err := parseWorktreeListPorcelain(stdout)
	if err != nil {
		client.logger.Error("parse worktree output: %v", err)
		return nil, err
	}

	// TODO: when Candidate shape and the relationship between Candidate and worktree become more stable
	// we can map the stdout directly to Candidate instead of having worktree as an intermediate layer.
	candidates := make([]zw.Candidate, 0, len(worktreeList))
	for _, worktree := range worktreeList {
		if strings.TrimSpace(worktree.Branch) == "" {
			// TODO: Handle detached HEAD worktrees once commit-based terms are defined.
			continue
		}

		branchName := normalizeLocalBranchName(worktree.Branch)
		directoryName := strings.TrimSpace(filepath.Base(strings.TrimSpace(worktree.Path)))

		candidate := zw.Candidate{
			Type:         zw.CandidateTypeWorktree,
			Display:      branchName,
			Target:       worktree.Path,
			CollisionKey: branchName,
		}

		candidate.AddTerms(
			zw.MatchTerm{Value: branchName, Source: zw.MatchTermSourceBranch},
			zw.MatchTerm{Value: directoryName, Source: zw.MatchTermSourceDirectory},
		)

		candidates = append(candidates, candidate)
	}

	client.logger.Debug("resolved %d worktree candidates", len(candidates))

	return candidates, nil
}

type worktree struct {
	Path   string
	Branch string
}

func parseWorktreeListPorcelain(data []byte) ([]worktree, error) {
	list := make([]worktree, 0, bytes.Count(data, []byte("\nworktree ")))

	scanner := bufio.NewScanner(bytes.NewReader(data))

	var current *worktree
	flush := func() error {
		if current == nil {
			return nil
		}
		if strings.TrimSpace(current.Path) == "" {
			return fmt.Errorf("%w: missing worktree path", ErrMalformedWorktreePorcelain)
		}
		list = append(list, *current)
		current = nil
		return nil
	}

	for scanner.Scan() {
		line := scanner.Text()

		// Worktree records are separated by blank lines.
		if line == "" {
			if err := flush(); err != nil {
				return nil, err
			}
			continue
		}

		key, value, _ := strings.Cut(line, " ")
		switch key {
		case "worktree":
			// Worktree records start with "worktree /path/to/worktree".
			if err := flush(); err != nil {
				return nil, err
			}

			current = &worktree{}
			current.Path = value
		case "branch":
			if current == nil {
				return nil, fmt.Errorf("%w: branch line before worktree line", ErrMalformedWorktreePorcelain)
			}

			current.Branch = value
		default:
			// Ignore unknown keys for forward compatibility.
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	// Handle output without trailing new line
	if err := flush(); err != nil {
		return nil, err
	}

	return list, nil
}
