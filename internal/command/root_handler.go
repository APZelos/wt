package command

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/apzelos/zw"
)

type WorktreeLister interface {
	ListWorktrees(ctx context.Context) ([]zw.Candidate, error)
}

type Matcher interface {
	Match(ctx context.Context, candidates []zw.Candidate, query string) ([]zw.Candidate, error)
}

type RootHandler struct {
	worktreeLister WorktreeLister
	matcher        Matcher
}

type RootHandlerDeps struct {
	WorktreeLister WorktreeLister
	Matcher        Matcher
}

func NewRootHandler(deps RootHandlerDeps) (*RootHandler, error) {
	if deps.WorktreeLister == nil {
		return nil, errors.New("worktree lister is required")
	}

	if deps.Matcher == nil {
		return nil, errors.New("matcher is required")
	}

	return &RootHandler{worktreeLister: deps.WorktreeLister, matcher: deps.Matcher}, nil
}

func (handler *RootHandler) Handle(ctx context.Context, queryInput string) (string, error) {
	query := normalizeRootQueryInput(queryInput)
	if query == "" {
		return "", fmt.Errorf("query cannot be empty")
	}

	candidates, err := handler.worktreeLister.ListWorktrees(ctx)
	if err != nil {
		return "", err
	}

	matches, err := handler.matcher.Match(ctx, candidates, query)
	if err != nil {
		return "", err
	}

	if len(matches) == 0 {
		return "", fmt.Errorf("no worktree matches query %q", query)
	}

	topMatches := topScoredMatches(matches)
	if len(topMatches) > 1 {
		return "", fmt.Errorf("multiple worktrees match query %q", query)
	}

	return topMatches[0].Target, nil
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

func normalizeRootQueryInput(input string) string {
	return strings.TrimSpace(input)
}
