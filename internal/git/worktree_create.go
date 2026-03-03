package git

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/apzelos/wt"
)

const (
	worktreeLayoutSubdirectoryDir = ".worktrees"
	defaultSiblingWorktreeFormat  = "${REPO}-${WORKTREE}"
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
	ErrSiblingWorktreeFormatMalformed   = errors.New("sibling worktree format placeholder is malformed")
	ErrUnsupportedSiblingFormatVariable = errors.New("unsupported sibling worktree format variable")
)

func (client *Client) CreateWorktreeForBranchCandidate(ctx context.Context, candidate wt.Candidate, layout wt.WorktreeLayout) (string, error) {
	branchName, branchTarget, trackRemoteBranch, err := resolveBranchCandidate(candidate)
	if err != nil {
		return "", err
	}

	switch layout {
	case wt.WorktreeLayout(""):
		return "", ErrWorktreeLayoutRequired
	case wt.WorktreeLayoutSibling, wt.WorktreeLayoutSubdir:
	default:
		return "", fmt.Errorf("%w %q", ErrUnsupportedWorktreeLayout, layout)
	}

	primaryWorktreeRoot, err := client.resolvePrimaryWorktreeRoot(ctx)
	if err != nil {
		return "", err
	}

	worktreePath, err := resolveWorktreePath(primaryWorktreeRoot, branchName, layout, client.siblingFormat)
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

func resolveBranchCandidate(candidate wt.Candidate) (string, string, bool, error) {
	switch candidate.Type {
	case wt.CandidateTypeLocalBranch:
		if candidate.Target == "" {
			return "", "", false, ErrLocalBranchTargetRequired
		}

		return candidate.Target, candidate.Target, false, nil
	case wt.CandidateTypeRemoteBranch:
		if candidate.Target == "" {
			return "", "", false, ErrRemoteBranchTargetRequired
		}

		if candidate.CollisionKey == "" {
			return "", "", false, ErrRemoteBranchCollisionKeyRequired
		}

		return candidate.CollisionKey, candidate.Target, true, nil
	case wt.CandidateTypeWorktree:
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

func resolveWorktreePath(primaryWorktreeRoot string, branchName string, layout wt.WorktreeLayout, siblingFormat string) (string, error) {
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
	case wt.WorktreeLayoutSibling:
		siblingDirectoryName, err := resolveSiblingWorktreeDirectoryName(
			normalizedPrimaryWorktreeRoot,
			branchName,
			siblingFormat,
		)
		if err != nil {
			return "", err
		}

		return filepath.Join(filepath.Dir(normalizedPrimaryWorktreeRoot), siblingDirectoryName), nil
	case wt.WorktreeLayoutSubdir:
		return filepath.Join(normalizedPrimaryWorktreeRoot, worktreeLayoutSubdirectoryDir, branchName), nil
	default:
		return "", fmt.Errorf("%w %q", ErrUnsupportedWorktreeLayout, layout)
	}
}

func resolveSiblingWorktreeDirectoryName(primaryWorktreeRoot string, worktreeName string, siblingFormat string) (string, error) {
	repositoryName := filepath.Base(primaryWorktreeRoot)
	resolvedFormat := strings.TrimSpace(siblingFormat)
	if resolvedFormat == "" {
		resolvedFormat = defaultSiblingWorktreeFormat
	}

	directoryName, err := expandSiblingFormat(resolvedFormat, map[string]string{
		"REPO":     repositoryName,
		"WORKTREE": worktreeName,
	})
	if err != nil {
		return "", fmt.Errorf("expand sibling worktree format %q: %w", resolvedFormat, err)
	}

	return directoryName, nil
}

func expandSiblingFormat(format string, variables map[string]string) (string, error) {
	var outputBuilder strings.Builder

	for index := 0; index < len(format); index++ {
		if format[index] != '$' {
			outputBuilder.WriteByte(format[index])
			continue
		}

		if index+1 >= len(format) || format[index+1] != '{' {
			outputBuilder.WriteByte(format[index])
			continue
		}

		placeholderContentStart := index + len("${")
		placeholderEndOffset := strings.IndexByte(format[placeholderContentStart:], '}')
		if placeholderEndOffset < 0 {
			return "", ErrSiblingWorktreeFormatMalformed
		}

		placeholderNameStart := placeholderContentStart
		placeholderNameEnd := placeholderNameStart + placeholderEndOffset
		placeholderName := format[placeholderNameStart:placeholderNameEnd]
		if placeholderName == "" || strings.Contains(placeholderName, "${") {
			return "", ErrSiblingWorktreeFormatMalformed
		}

		replacementValue, ok := variables[placeholderName]
		if !ok {
			return "", fmt.Errorf("%w %q", ErrUnsupportedSiblingFormatVariable, placeholderName)
		}

		outputBuilder.WriteString(replacementValue)
		index = placeholderNameEnd
	}

	return outputBuilder.String(), nil
}

func buildWorktreeAddCommandArguments(worktreePath string, localBranchName string, branchTarget string, trackRemoteBranch bool) []string {
	if trackRemoteBranch {
		return []string{"worktree", "add", "--track", "-b", localBranchName, worktreePath, branchTarget}
	}

	return []string{"worktree", "add", worktreePath, branchTarget}
}
