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

	switch len(matches) {
	case 0:
		return "", fmt.Errorf("no worktree matches query %q", query)
	case 1:
		return matches[0].Target, nil
	default:
		return "", fmt.Errorf("multiple worktrees match query %q", query)
	}
}

func normalizeRootQueryInput(input string) string {
	return strings.TrimSpace(input)
}
