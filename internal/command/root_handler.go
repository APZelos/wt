package command

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/apzelos/zw"
	"github.com/apzelos/zw/internal/prompt"
)

const (
	confirmCreateWorktreeMessageFormat = "Create worktree for %s?"
	selectWorktreeLayoutTitle          = "Choose layout:"
)

var (
	ErrRootCandidateListersRequired  = errors.New("candidate listers are required")
	ErrRootMatcherRequired           = errors.New("matcher is required")
	ErrRootPrompterRequired          = errors.New("prompter is required")
	ErrRootWorktreeCreatorRequired   = errors.New("worktree creator is required")
	ErrRootLayoutPersisterRequired   = errors.New("worktree layout persister is required")
	ErrRootQueryRequired             = errors.New("query cannot be empty")
	ErrRootNoWorktreeMatch           = errors.New("no worktree matches query")
	ErrRootMultipleWorktreeMatches   = errors.New("multiple worktrees match query")
	ErrRootUnsupportedCandidateType  = errors.New("unsupported candidate type")
	ErrRootCreateWorktreeDeclined    = errors.New("worktree creation declined for branch")
	ErrRootSelectedLayoutRequired    = errors.New("selected worktree layout is required")
	ErrRootCandidateListerSource     = errors.New("candidate lister for source")
	ErrRootUnsupportedWorktreeLayout = errors.New("unsupported root handler worktree layout")
)

type CandidateLister func(ctx context.Context) ([]zw.Candidate, error)

type Matcher interface {
	Match(ctx context.Context, candidates []zw.Candidate, query string) ([]zw.Candidate, error)
}

type Prompter interface {
	Confirm(ctx context.Context, promptInput prompt.ConfirmPrompt) (bool, error)
	SelectOne(ctx context.Context, promptInput prompt.SelectOnePrompt) (string, error)
}

type WorktreeCreator interface {
	CreateWorktreeForBranchCandidate(ctx context.Context, candidate zw.Candidate, layout zw.WorktreeLayout) (string, error)
}

type WorktreeLayoutPersister interface {
	PersistLocalWorktreeLayout(layout zw.WorktreeLayout) error
}

type RootHandler struct {
	candidateListers        []CandidateLister
	matcher                 Matcher
	prompter                Prompter
	worktreeCreator         WorktreeCreator
	worktreeLayoutPersister WorktreeLayoutPersister
	resolvedWorktreeLayout  zw.WorktreeLayout
}

type RootHandlerDeps struct {
	CandidateListers        []CandidateLister
	Matcher                 Matcher
	Prompter                Prompter
	WorktreeCreator         WorktreeCreator
	WorktreeLayoutPersister WorktreeLayoutPersister
	WorktreeLayout          zw.WorktreeLayout
}

func NewRootHandler(deps RootHandlerDeps) (*RootHandler, error) {
	if len(deps.CandidateListers) == 0 {
		return nil, ErrRootCandidateListersRequired
	}

	if deps.Matcher == nil {
		return nil, ErrRootMatcherRequired
	}

	if deps.Prompter == nil {
		return nil, ErrRootPrompterRequired
	}

	if deps.WorktreeCreator == nil {
		return nil, ErrRootWorktreeCreatorRequired
	}

	if deps.WorktreeLayoutPersister == nil {
		return nil, ErrRootLayoutPersisterRequired
	}

	if err := validateRootHandlerWorktreeLayout(deps.WorktreeLayout); err != nil {
		return nil, err
	}

	return &RootHandler{
		candidateListers:        deps.CandidateListers,
		matcher:                 deps.Matcher,
		prompter:                deps.Prompter,
		worktreeCreator:         deps.WorktreeCreator,
		worktreeLayoutPersister: deps.WorktreeLayoutPersister,
		resolvedWorktreeLayout:  deps.WorktreeLayout,
	}, nil
}

func (handler *RootHandler) Handle(ctx context.Context, queryInput string) (string, error) {
	query := normalizeRootQueryInput(queryInput)
	if query == "" {
		return "", ErrRootQueryRequired
	}

	candidates, err := listCandidates(ctx, handler.candidateListers)
	if err != nil {
		return "", err
	}

	matches, err := handler.matcher.Match(ctx, candidates, query)
	if err != nil {
		return "", fmt.Errorf("match query %q: %w", query, err)
	}

	if len(matches) == 0 {
		return "", fmt.Errorf("%w %q", ErrRootNoWorktreeMatch, query)
	}

	topMatches := topScoredMatches(matches)
	if len(topMatches) > 1 {
		return "", fmt.Errorf("%w %q", ErrRootMultipleWorktreeMatches, query)
	}

	topMatch := topMatches[0]

	switch topMatch.Type {
	case zw.CandidateTypeWorktree:
		return topMatch.Target, nil
	case zw.CandidateTypeLocalBranch, zw.CandidateTypeRemoteBranch:
		return handler.handleBranchTopMatch(ctx, topMatch)
	default:
		return "", fmt.Errorf("%w %q", ErrRootUnsupportedCandidateType, topMatch.Type)
	}
}

func (handler *RootHandler) handleBranchTopMatch(ctx context.Context, branchCandidate zw.Candidate) (string, error) {
	shouldCreateWorktree, err := handler.prompter.Confirm(ctx, prompt.ConfirmPrompt{
		Message:    fmt.Sprintf(confirmCreateWorktreeMessageFormat, branchCandidateDisplay(branchCandidate)),
		DefaultYes: true,
	})
	if err != nil {
		return "", fmt.Errorf("confirm worktree creation for branch %q: %w", branchCandidateDisplay(branchCandidate), err)
	}

	if !shouldCreateWorktree {
		return "", fmt.Errorf("%w %q", ErrRootCreateWorktreeDeclined, branchCandidateDisplay(branchCandidate))
	}

	worktreeLayout, err := handler.resolveWorktreeLayout(ctx)
	if err != nil {
		return "", err
	}

	worktreePath, err := handler.worktreeCreator.CreateWorktreeForBranchCandidate(ctx, branchCandidate, worktreeLayout)
	if err != nil {
		return "", fmt.Errorf("create worktree for branch %q: %w", branchCandidateDisplay(branchCandidate), err)
	}

	return worktreePath, nil
}

func (handler *RootHandler) resolveWorktreeLayout(ctx context.Context) (zw.WorktreeLayout, error) {
	if err := ctx.Err(); err != nil {
		return "", fmt.Errorf("resolve worktree layout: %w", err)
	}

	if handler.resolvedWorktreeLayout != "" {
		return handler.resolvedWorktreeLayout, nil
	}

	selectedLayoutValue, err := handler.prompter.SelectOne(ctx, prompt.SelectOnePrompt{
		Title: selectWorktreeLayoutTitle,
		Options: []prompt.SelectOneOption{
			{Value: string(zw.WorktreeLayoutSibling), Label: string(zw.WorktreeLayoutSibling)},
			{Value: string(zw.WorktreeLayoutSubdir), Label: string(zw.WorktreeLayoutSubdir)},
		},
	})
	if err != nil {
		return "", fmt.Errorf("select worktree layout: %w", err)
	}

	selectedLayoutValue = strings.TrimSpace(selectedLayoutValue)
	worktreeLayout := zw.WorktreeLayout(selectedLayoutValue)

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

func listCandidates(ctx context.Context, candidateListers []CandidateLister) ([]zw.Candidate, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("list candidates: %w", err)
	}

	blockedCollisionKeys := make(map[string]struct{})
	seenIdentityKeys := make(map[string]struct{})
	mergedCandidates := make([]zw.Candidate, 0)

	for candidateListerIndex, candidateLister := range candidateListers {
		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("list candidates from source #%d: %w", candidateListerIndex+1, err)
		}

		if candidateLister == nil {
			return nil, fmt.Errorf("%w #%d is nil", ErrRootCandidateListerSource, candidateListerIndex+1)
		}

		sourceCandidates, err := candidateLister(ctx)
		if err != nil {
			return nil, fmt.Errorf("list candidates for source #%d: %w", candidateListerIndex+1, err)
		}

		acceptedCollisionKeys := make(map[string]struct{})

		for _, candidate := range sourceCandidates {
			if err := ctx.Err(); err != nil {
				return nil, fmt.Errorf("merge candidates from source #%d: %w", candidateListerIndex+1, err)
			}

			collisionKey := candidate.CollisionKey
			if collisionKey != "" {
				if _, hasHigherPriorityCollision := blockedCollisionKeys[collisionKey]; hasHigherPriorityCollision {
					continue
				}
			}

			identityKey := candidateIdentityKey(candidate)
			if _, isDuplicateCandidate := seenIdentityKeys[identityKey]; isDuplicateCandidate {
				continue
			}

			mergedCandidates = append(mergedCandidates, candidate)
			seenIdentityKeys[identityKey] = struct{}{}

			if collisionKey != "" {
				acceptedCollisionKeys[collisionKey] = struct{}{}
			}
		}

		for collisionKey := range acceptedCollisionKeys {
			blockedCollisionKeys[collisionKey] = struct{}{}
		}
	}

	return mergedCandidates, nil
}

func topScoredMatches(matches []zw.Candidate) []zw.Candidate {
	topScore := matches[0].Score
	topMatches := []zw.Candidate{matches[0]}

	for candidateIndex := 1; candidateIndex < len(matches); candidateIndex++ {
		candidate := matches[candidateIndex]

		if candidate.Score > topScore {
			topScore = candidate.Score
			topMatches = topMatches[:0]
			topMatches = append(topMatches, candidate)
			continue
		}

		if candidate.Score == topScore {
			topMatches = append(topMatches, candidate)
		}
	}

	return topMatches
}

func candidateIdentityKey(candidate zw.Candidate) string {
	return fmt.Sprintf("%s\x00%s", candidate.Type, strings.TrimSpace(candidate.Target))
}

func normalizeRootQueryInput(input string) string {
	return strings.TrimSpace(input)
}

func validateRootHandlerWorktreeLayout(layout zw.WorktreeLayout) error {
	switch layout {
	case "", zw.WorktreeLayoutSibling, zw.WorktreeLayoutSubdir:
		return nil
	default:
		return fmt.Errorf("%w %q", ErrRootUnsupportedWorktreeLayout, layout)
	}
}

func branchCandidateDisplay(candidate zw.Candidate) string {
	candidateDisplay := strings.TrimSpace(candidate.Display)
	if candidateDisplay != "" {
		return candidateDisplay
	}

	return strings.TrimSpace(candidate.Target)
}
