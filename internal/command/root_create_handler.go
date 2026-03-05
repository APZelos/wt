package command

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/apzelos/wt"
	"github.com/apzelos/wt/internal/prompt"
)

const (
	createPromptWorktreeNameMessage = "Worktree name"
	createPromptBaseBranchMessage   = "Base branch"
)

var (
	ErrRootCreateMatcherRequired           = errors.New("create matcher is required")
	ErrRootCreatePrompterRequired          = errors.New("create prompter is required")
	ErrRootCreateWorktreeCreatorRequired   = errors.New("create worktree creator is required")
	ErrRootCreateLayoutPersisterRequired   = errors.New("create worktree layout persister is required")
	ErrRootCreateModeExactBranchExists     = errors.New("exact branch candidate already exists in create mode")
	ErrRootCreateModeWorktreeNameRequired  = errors.New("create mode worktree name is required")
	ErrRootCreateModeBaseBranchRequired    = errors.New("create mode base branch is required")
	ErrRootCreateModeCurrentBranchRequired = errors.New("create mode current branch is required")
)

type RootCreatePrompter interface {
	TextInput(ctx context.Context, promptInput prompt.TextInputPrompt) (string, error)
	SelectOne(ctx context.Context, promptInput prompt.SelectOnePrompt) (string, error)
}

type RootCreateWorktreeCreator interface {
	CurrentBranch(ctx context.Context) (string, error)
	CreateWorktreeForNewBranch(ctx context.Context, worktreeName string, baseBranch string, layout wt.WorktreeLayout) (string, error)
}

type RootCreateHandler struct {
	candidateListers        []CandidateLister
	exactMatcher            Matcher
	prompter                RootCreatePrompter
	worktreeCreator         RootCreateWorktreeCreator
	worktreeLayoutPersister WorktreeLayoutPersister
	resolvedWorktreeLayout  wt.WorktreeLayout
}

type RootCreateHandlerDeps struct {
	CandidateListers        []CandidateLister
	ExactMatcher            Matcher
	Prompter                RootCreatePrompter
	WorktreeCreator         RootCreateWorktreeCreator
	WorktreeLayoutPersister WorktreeLayoutPersister
	WorktreeLayout          wt.WorktreeLayout
}

func NewRootCreateHandler(deps RootCreateHandlerDeps) (*RootCreateHandler, error) {
	if len(deps.CandidateListers) == 0 {
		return nil, ErrRootCandidateListersRequired
	}

	if deps.ExactMatcher == nil {
		return nil, ErrRootCreateMatcherRequired
	}

	if deps.Prompter == nil {
		return nil, ErrRootCreatePrompterRequired
	}

	if deps.WorktreeCreator == nil {
		return nil, ErrRootCreateWorktreeCreatorRequired
	}

	if deps.WorktreeLayoutPersister == nil {
		return nil, ErrRootCreateLayoutPersisterRequired
	}

	if err := validateRootHandlerWorktreeLayout(deps.WorktreeLayout); err != nil {
		return nil, err
	}

	return &RootCreateHandler{
		candidateListers:        deps.CandidateListers,
		exactMatcher:            deps.ExactMatcher,
		prompter:                deps.Prompter,
		worktreeCreator:         deps.WorktreeCreator,
		worktreeLayoutPersister: deps.WorktreeLayoutPersister,
		resolvedWorktreeLayout:  deps.WorktreeLayout,
	}, nil
}

func (handler *RootCreateHandler) Handle(ctx context.Context, queryInput string) (string, error) {
	query := normalizeRootQueryInput(queryInput)
	if query == "" {
		return "", ErrRootQueryRequired
	}

	candidates, err := listCandidates(ctx, handler.candidateListers)
	if err != nil {
		return "", err
	}

	exactMatches, err := handler.exactMatcher.Match(ctx, candidates, query)
	if err != nil {
		return "", fmt.Errorf("exact match query %q: %w", query, err)
	}

	if len(exactMatches) > 0 {
		topMatches := topScoredMatches(exactMatches)
		if len(topMatches) > 1 {
			return "", fmt.Errorf("%w %q", ErrRootMultipleWorktreeMatches, query)
		}

		topMatch := topMatches[0]

		switch topMatch.Type {
		case wt.CandidateTypeWorktree:
			return topMatch.Target, nil
		case wt.CandidateTypeLocalBranch, wt.CandidateTypeRemoteBranch:
			return "", fmt.Errorf("%w %q", ErrRootCreateModeExactBranchExists, branchCandidateDisplay(topMatch))
		default:
			return "", fmt.Errorf("%w %q", ErrRootUnsupportedCandidateType, topMatch.Type)
		}
	}

	currentBranch, err := handler.worktreeCreator.CurrentBranch(ctx)
	if err != nil {
		return "", fmt.Errorf("resolve current branch: %w", err)
	}

	currentBranch = strings.TrimSpace(currentBranch)
	if currentBranch == "" {
		return "", ErrRootCreateModeCurrentBranchRequired
	}

	worktreeName, baseBranch, err := handler.promptCreateInputs(ctx, query, currentBranch)
	if err != nil {
		return "", err
	}

	worktreeLayout, err := handler.resolveWorktreeLayout(ctx)
	if err != nil {
		return "", err
	}

	worktreePath, err := handler.worktreeCreator.CreateWorktreeForNewBranch(ctx, worktreeName, baseBranch, worktreeLayout)
	if err != nil {
		return "", fmt.Errorf("create worktree for new branch %q from base %q: %w", worktreeName, baseBranch, err)
	}

	return worktreePath, nil
}

func (handler *RootCreateHandler) promptCreateInputs(ctx context.Context, query string, currentBranch string) (string, string, error) {
	worktreeName, err := handler.prompter.TextInput(ctx, prompt.TextInputPrompt{
		Message:      createPromptWorktreeNameMessage,
		DefaultValue: query,
		Required:     true,
	})
	if err != nil {
		return "", "", fmt.Errorf("prompt worktree name: %w", err)
	}

	worktreeName = strings.TrimSpace(worktreeName)
	if worktreeName == "" {
		return "", "", ErrRootCreateModeWorktreeNameRequired
	}

	baseBranch, err := handler.prompter.TextInput(ctx, prompt.TextInputPrompt{
		Message:      createPromptBaseBranchMessage,
		DefaultValue: currentBranch,
		Required:     true,
	})
	if err != nil {
		return "", "", fmt.Errorf("prompt base branch: %w", err)
	}

	baseBranch = strings.TrimSpace(baseBranch)
	if baseBranch == "" {
		return "", "", ErrRootCreateModeBaseBranchRequired
	}

	return worktreeName, baseBranch, nil
}

func (handler *RootCreateHandler) resolveWorktreeLayout(ctx context.Context) (wt.WorktreeLayout, error) {
	if err := ctx.Err(); err != nil {
		return "", fmt.Errorf("resolve worktree layout: %w", err)
	}

	if handler.resolvedWorktreeLayout != "" {
		return handler.resolvedWorktreeLayout, nil
	}

	selectedLayoutValue, err := handler.prompter.SelectOne(ctx, prompt.SelectOnePrompt{
		Title: selectWorktreeLayoutTitle,
		Options: []prompt.SelectOneOption{
			{Value: string(wt.WorktreeLayoutSibling), Label: string(wt.WorktreeLayoutSibling)},
			{Value: string(wt.WorktreeLayoutSubdir), Label: string(wt.WorktreeLayoutSubdir)},
		},
	})
	if err != nil {
		return "", fmt.Errorf("select worktree layout: %w", err)
	}

	selectedLayoutValue = strings.TrimSpace(selectedLayoutValue)
	worktreeLayout := wt.WorktreeLayout(selectedLayoutValue)

	if worktreeLayout == "" {
		return "", ErrRootSelectedLayoutRequired
	}

	if err := validateRootHandlerWorktreeLayout(worktreeLayout); err != nil {
		return "", err
	}

	err = handler.worktreeLayoutPersister.PersistLocalWorktreeLayout(worktreeLayout)
	if err != nil {
		return "", fmt.Errorf("persist local worktree layout: %w", err)
	}

	handler.resolvedWorktreeLayout = worktreeLayout

	return worktreeLayout, nil
}
