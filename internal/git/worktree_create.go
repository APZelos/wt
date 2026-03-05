package git

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/apzelos/wt"
)

const (
	defaultWorktreeLayoutSubdirectoryDir = ".worktrees"
	defaultSiblingWorktreeFormat         = "${REPO}-${WORKTREE}"
)

var (
	ErrLocalBranchTargetRequired        = errors.New("local branch target is required")
	ErrRemoteBranchTargetRequired       = errors.New("remote branch target is required")
	ErrRemoteBranchCollisionKeyRequired = errors.New("remote branch collision key is required")
	ErrUnsupportedBranchCandidateType   = errors.New("unsupported branch candidate type")
	ErrCreateWorktreeNameRequired       = errors.New("create worktree name is required")
	ErrCreateWorktreeBaseBranchRequired = errors.New("create worktree base branch is required")
	ErrWorktreeLayoutRequired           = errors.New("worktree layout is required")
	ErrUnsupportedWorktreeLayout        = errors.New("unsupported worktree layout")
	ErrBranchNameRequired               = errors.New("branch name is required")
	ErrPrimaryWorktreeRootRequired      = errors.New("primary worktree root is required")
	ErrPrimaryWorktreeRootAbsolute      = errors.New("primary worktree root must be absolute")
	ErrWorktreeDirectoryNameRequired    = errors.New("worktree directory name is required")
	ErrWorktreeDirectoryNameRelative    = errors.New("worktree directory name must be relative")
	ErrWorktreeDirectoryNameTraversal   = errors.New("worktree directory name must not contain traversal segments")
	ErrInvalidSubdirRootDirectoryName   = errors.New("invalid subdir root directory name")
	ErrSlugifiedWorktreeNameEmpty       = errors.New("slugified worktree directory name is empty")
	ErrSiblingWorktreeFormatMalformed   = errors.New("sibling worktree format placeholder is malformed")
	ErrUnsupportedSiblingFormatVariable = errors.New("unsupported sibling worktree format variable")
)

type worktreePathOptions struct {
	layout        wt.WorktreeLayout
	siblingFormat string
	subdirDir     string
	slugify       bool
}

func (client *Client) CreateWorktreeForBranchCandidate(ctx context.Context, candidate wt.Candidate, layout wt.WorktreeLayout) (string, error) {
	branchName, branchTarget, trackRemoteBranch, err := resolveBranchCandidate(candidate)
	if err != nil {
		return "", err
	}

	if err := validateCreateWorktreeLayout(layout); err != nil {
		return "", err
	}

	primaryWorktreeRoot, err := client.resolvePrimaryWorktreeRoot(ctx)
	if err != nil {
		return "", err
	}

	worktreePath, err := resolveWorktreePath(primaryWorktreeRoot, branchName, worktreePathOptions{
		layout:        layout,
		siblingFormat: client.siblingFormat,
		subdirDir:     client.subdirDir,
		slugify:       client.slugify,
	})
	if err != nil {
		return "", err
	}

	commandArguments := buildWorktreeAddCommandArguments(worktreePath, branchName, branchTarget, trackRemoteBranch)
	if err := client.runWorktreeAddCommand(ctx, commandArguments); err != nil {
		return "", err
	}

	client.logger.Debug("created worktree at %s", worktreePath)

	return worktreePath, nil
}

func (client *Client) CreateWorktreeForNewBranch(
	ctx context.Context,
	worktreeName string,
	baseBranch string,
	layout wt.WorktreeLayout,
) (string, error) {
	normalizedWorktreeName := normalizeBranchName(worktreeName)
	if normalizedWorktreeName == "" {
		return "", ErrCreateWorktreeNameRequired
	}

	normalizedBaseBranch := normalizeBranchName(baseBranch)
	if normalizedBaseBranch == "" {
		return "", ErrCreateWorktreeBaseBranchRequired
	}

	if err := validateCreateWorktreeLayout(layout); err != nil {
		return "", err
	}

	primaryWorktreeRoot, err := client.resolvePrimaryWorktreeRoot(ctx)
	if err != nil {
		return "", err
	}

	worktreePath, err := resolveWorktreePath(primaryWorktreeRoot, normalizedWorktreeName, worktreePathOptions{
		layout:        layout,
		siblingFormat: client.siblingFormat,
		subdirDir:     client.subdirDir,
		slugify:       client.slugify,
	})
	if err != nil {
		return "", err
	}

	commandArguments := []string{"worktree", "add", "-b", normalizedWorktreeName, worktreePath, normalizedBaseBranch}
	if err := client.runWorktreeAddCommand(ctx, commandArguments); err != nil {
		return "", err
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

func validateCreateWorktreeLayout(layout wt.WorktreeLayout) error {
	switch layout {
	case wt.WorktreeLayout(""):
		return ErrWorktreeLayoutRequired
	case wt.WorktreeLayoutSibling, wt.WorktreeLayoutSubdir:
		return nil
	default:
		return fmt.Errorf("%w %q", ErrUnsupportedWorktreeLayout, layout)
	}
}

func (client *Client) runWorktreeAddCommand(ctx context.Context, commandArguments []string) error {
	commandSummary := strings.Join(commandArguments, " ")

	client.logger.Debug("running git command: git %s", commandSummary)

	_, stderr, err := client.runner.Run(ctx, commandArguments...)

	stderrOutput := strings.TrimSpace(string(stderr))
	if stderrOutput != "" {
		client.logger.Debug("git worktree add stderr: %s", stderrOutput)
	}

	if err != nil {
		client.logger.Error("git command failed: git %s: %v", commandSummary, err)
		return fmt.Errorf("git %s: %w", commandSummary, err)
	}

	return nil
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

func resolveWorktreePath(primaryWorktreeRoot string, branchName string, options worktreePathOptions) (string, error) {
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

	switch options.layout {
	case wt.WorktreeLayoutSibling:
		siblingDirectoryName, err := resolveSiblingWorktreeDirectoryName(
			normalizedPrimaryWorktreeRoot,
			branchName,
			options.siblingFormat,
			options.slugify,
		)
		if err != nil {
			return "", fmt.Errorf("resolve sibling worktree directory name for branch %q: %w", branchName, err)
		}

		return filepath.Join(filepath.Dir(normalizedPrimaryWorktreeRoot), siblingDirectoryName), nil
	case wt.WorktreeLayoutSubdir:
		directoryName, err := sanitizeWorktreeDirectoryName(branchName, options.slugify)
		if err != nil {
			return "", fmt.Errorf("sanitize subdir worktree directory name for branch %q: %w", branchName, err)
		}

		subdirRootDirectoryName, err := resolveSubdirRootDirectoryName(options.subdirDir)
		if err != nil {
			return "", fmt.Errorf("resolve subdir root directory name: %w", err)
		}

		return filepath.Join(normalizedPrimaryWorktreeRoot, subdirRootDirectoryName, directoryName), nil
	default:
		return "", fmt.Errorf("%w %q", ErrUnsupportedWorktreeLayout, options.layout)
	}
}

func resolveSubdirRootDirectoryName(configuredValue string) (string, error) {
	normalizedValue := strings.TrimSpace(configuredValue)
	if normalizedValue == "" {
		return defaultWorktreeLayoutSubdirectoryDir, nil
	}

	if filepath.IsAbs(normalizedValue) {
		return "", fmt.Errorf("%w %q", ErrInvalidSubdirRootDirectoryName, configuredValue)
	}

	if normalizedValue == "." || normalizedValue == ".." {
		return "", fmt.Errorf("%w %q", ErrInvalidSubdirRootDirectoryName, configuredValue)
	}

	if strings.Contains(normalizedValue, "/") || strings.Contains(normalizedValue, "\\") {
		return "", fmt.Errorf("%w %q", ErrInvalidSubdirRootDirectoryName, configuredValue)
	}

	return normalizedValue, nil
}

func resolveSiblingWorktreeDirectoryName(primaryWorktreeRoot string, worktreeName string, siblingFormat string, slugify bool) (string, error) {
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

	directoryName, err = sanitizeWorktreeDirectoryName(directoryName, slugify)
	if err != nil {
		return "", fmt.Errorf("sanitize sibling worktree directory name: %w", err)
	}

	return directoryName, nil
}

func sanitizeWorktreeDirectoryName(input string, slugify bool) (string, error) {
	normalizedInput := strings.TrimSpace(input)
	if slugify {
		slugifiedDirectoryName := slugifyWorktreeDirectoryName(normalizedInput)
		if slugifiedDirectoryName == "" {
			return "", ErrSlugifiedWorktreeNameEmpty
		}

		normalizedInput = slugifiedDirectoryName
	}

	if normalizedInput == "" {
		return "", ErrWorktreeDirectoryNameRequired
	}

	if filepath.IsAbs(normalizedInput) {
		return "", ErrWorktreeDirectoryNameRelative
	}

	for _, segment := range splitWorktreeDirectoryNameSegments(normalizedInput) {
		if segment == "." || segment == ".." {
			return "", ErrWorktreeDirectoryNameTraversal
		}
	}

	return normalizedInput, nil
}

func slugifyWorktreeDirectoryName(input string) string {
	normalizedInput := strings.TrimSpace(input)

	var outputBuilder strings.Builder
	previousCharacterDash := false

	for _, character := range normalizedInput {
		replacement := character
		if character == '/' || character == '\\' || unicode.IsSpace(character) || !isAllowedWorktreeSlugCharacter(character) {
			replacement = '-'
		}

		if replacement == '-' {
			if !previousCharacterDash {
				outputBuilder.WriteRune('-')
				previousCharacterDash = true
			}

			continue
		}

		outputBuilder.WriteRune(replacement)
		previousCharacterDash = false
	}

	return strings.Trim(outputBuilder.String(), "-.")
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

func splitWorktreeDirectoryNameSegments(input string) []string {
	return strings.FieldsFunc(input, func(character rune) bool {
		return character == '/' || character == '\\'
	})
}

func isAllowedWorktreeSlugCharacter(character rune) bool {
	return (character >= 'A' && character <= 'Z') ||
		(character >= 'a' && character <= 'z') ||
		(character >= '0' && character <= '9') ||
		character == '.' ||
		character == '_' ||
		character == '-'
}
