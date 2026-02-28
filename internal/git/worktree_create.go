package git

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/apzelos/zw"
)

const (
	worktreeLayoutSubdirectoryDir = ".worktrees"
)

var (
	ErrLocalBranchTargetRequired        = errors.New("local branch target is required")
	ErrRemoteBranchTargetRequired       = errors.New("remote branch target is required")
	ErrRemoteBranchCollisionKeyRequired = errors.New("remote branch collision key is required")
	ErrUnsupportedBranchCandidateType   = errors.New("unsupported branch candidate type")
	ErrWorktreeLayoutRequired           = errors.New("worktree layout is required")
	ErrUnsupportedWorktreeLayout        = errors.New("unsupported worktree layout")
	ErrBranchNameRequired               = errors.New("branch name is required")
	ErrPrimaryWorktreeRootRequired      = errors.New("primary worktree root is required")
	ErrPrimaryWorktreeRootAbsolute      = errors.New("primary worktree root must be absolute")
)

func (client *Client) CreateWorktreeForBranchCandidate(ctx context.Context, candidate zw.Candidate, layout zw.WorktreeLayout) (string, error) {
	branchName, branchTarget, trackRemoteBranch, err := resolveBranchCandidate(candidate)
	if err != nil {
		return "", err
	}

	switch layout {
	case zw.WorktreeLayout(""):
		return "", ErrWorktreeLayoutRequired
	case zw.WorktreeLayoutSibling, zw.WorktreeLayoutSubdir:
	default:
		return "", fmt.Errorf("%w %q", ErrUnsupportedWorktreeLayout, layout)
	}

	primaryWorktreeRoot, err := client.resolvePrimaryWorktreeRoot(ctx)
	if err != nil {
		return "", err
	}

	worktreePath, err := resolveWorktreePath(primaryWorktreeRoot, branchName, layout)
	if err != nil {
		return "", err
	}

	commandArguments := buildWorktreeAddCommandArguments(worktreePath, branchName, branchTarget, trackRemoteBranch)
	commandSummary := strings.Join(commandArguments, " ")

	client.logger.Debug("running git command: git %s", commandSummary)

	_, stderr, err := client.runner.Run(ctx, commandArguments...)

	stderrOutput := strings.TrimSpace(string(stderr))
	if stderrOutput != "" {
		client.logger.Debug("git worktree add stderr: %s", stderrOutput)
	}

	if err != nil {
		client.logger.Error("git command failed: git %s: %v", commandSummary, err)
		return "", fmt.Errorf("git %s: %w", commandSummary, err)
	}

	client.logger.Debug("created worktree at %s", worktreePath)

	return worktreePath, nil
}

func resolveBranchCandidate(candidate zw.Candidate) (string, string, bool, error) {
	switch candidate.Type {
	case zw.CandidateTypeLocalBranch:
		if candidate.Target == "" {
			return "", "", false, ErrLocalBranchTargetRequired
		}

		return candidate.Target, candidate.Target, false, nil
	case zw.CandidateTypeRemoteBranch:
		if candidate.Target == "" {
			return "", "", false, ErrRemoteBranchTargetRequired
		}

		if candidate.CollisionKey == "" {
			return "", "", false, ErrRemoteBranchCollisionKeyRequired
		}

		return candidate.CollisionKey, candidate.Target, true, nil
	case zw.CandidateTypeWorktree:
		return "", "", false, fmt.Errorf("%w %q", ErrUnsupportedBranchCandidateType, candidate.Type)
	default:
		return "", "", false, fmt.Errorf("%w %q", ErrUnsupportedBranchCandidateType, candidate.Type)
	}
}

func (client *Client) resolvePrimaryWorktreeRoot(ctx context.Context) (string, error) {
	rootResolver, err := NewRootResolver(RootResolverDeps{Runner: client.runner})
	if err != nil {
		return "", fmt.Errorf("create root resolver: %w", err)
	}

	currentWorktreeRoot, err := rootResolver.FindWorktreeRoot(ctx, ".")
	if err != nil {
		return "", fmt.Errorf("resolve current worktree root: %w", err)
	}

	primaryWorktreeRoot, err := rootResolver.FindPrimaryWorktreeRoot(ctx, currentWorktreeRoot)
	if err != nil {
		return "", fmt.Errorf("resolve primary worktree root: %w", err)
	}

	return filepath.Clean(primaryWorktreeRoot), nil
}

func resolveWorktreePath(primaryWorktreeRoot string, branchName string, layout zw.WorktreeLayout) (string, error) {
	if branchName == "" {
		return "", ErrBranchNameRequired
	}

	if primaryWorktreeRoot == "" {
		return "", ErrPrimaryWorktreeRootRequired
	}

	normalizedPrimaryWorktreeRoot := filepath.Clean(primaryWorktreeRoot)
	if normalizedPrimaryWorktreeRoot == "." {
		return "", ErrPrimaryWorktreeRootRequired
	}

	if !filepath.IsAbs(normalizedPrimaryWorktreeRoot) {
		return "", ErrPrimaryWorktreeRootAbsolute
	}

	switch layout {
	case zw.WorktreeLayoutSibling:
		return filepath.Join(filepath.Dir(normalizedPrimaryWorktreeRoot), branchName), nil
	case zw.WorktreeLayoutSubdir:
		return filepath.Join(normalizedPrimaryWorktreeRoot, worktreeLayoutSubdirectoryDir, branchName), nil
	default:
		return "", fmt.Errorf("%w %q", ErrUnsupportedWorktreeLayout, layout)
	}
}

func buildWorktreeAddCommandArguments(worktreePath string, localBranchName string, branchTarget string, trackRemoteBranch bool) []string {
	if trackRemoteBranch {
		return []string{"worktree", "add", "--track", "-b", localBranchName, worktreePath, branchTarget}
	}

	return []string{"worktree", "add", worktreePath, branchTarget}
}
