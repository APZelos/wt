package command

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/apzelos/zw"
)

type CandidateLister func(ctx context.Context) ([]zw.Candidate, error)

type Matcher interface {
	Match(ctx context.Context, candidates []zw.Candidate, query string) ([]zw.Candidate, error)
}

type RootHandler struct {
	candidateListers []CandidateLister
	matcher          Matcher
}

type RootHandlerDeps struct {
	CandidateListers []CandidateLister
	Matcher          Matcher
}

func NewRootHandler(deps RootHandlerDeps) (*RootHandler, error) {
	if len(deps.CandidateListers) == 0 {
		return nil, errors.New("candidate listers are required")
	}

	if deps.Matcher == nil {
		return nil, errors.New("matcher is required")
	}

	return &RootHandler{candidateListers: deps.CandidateListers, matcher: deps.Matcher}, nil
}

func (handler *RootHandler) Handle(ctx context.Context, queryInput string) (string, error) {
	query := normalizeRootQueryInput(queryInput)
	if query == "" {
		return "", fmt.Errorf("query cannot be empty")
	}

	candidates, err := listCandidates(ctx, handler.candidateListers)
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

func listCandidates(ctx context.Context, candidateListers []CandidateLister) ([]zw.Candidate, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	blockedCollisionKeys := make(map[string]struct{})
	seenIdentityKeys := make(map[string]struct{})
	mergedCandidates := make([]zw.Candidate, 0)

	for candidateListerIndex, candidateLister := range candidateListers {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		if candidateLister == nil {
			return nil, fmt.Errorf("candidate lister for source #%d is nil", candidateListerIndex+1)
		}

		sourceCandidates, err := candidateLister(ctx)
		if err != nil {
			return nil, fmt.Errorf("list candidates for source #%d: %w", candidateListerIndex+1, err)
		}

		acceptedCollisionKeys := make(map[string]struct{})

		for _, candidate := range sourceCandidates {
			if err := ctx.Err(); err != nil {
				return nil, err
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
