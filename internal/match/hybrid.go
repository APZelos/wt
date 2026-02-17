package match

import (
	"context"
	"errors"

	"github.com/apzelos/zw"
)

type Matcher interface {
	Match(ctx context.Context, candidates []zw.Candidate, query string) ([]zw.Candidate, error)
}

type HybridMatcher struct {
	exactMatcher Matcher
	fuzzyMatcher Matcher
	logger       zw.Logger
}

type HybridMatcherDeps struct {
	ExactMatcher Matcher
	FuzzyMatcher Matcher
	Logger       zw.Logger
}

func NewHybridMatcher(deps HybridMatcherDeps) (*HybridMatcher, error) {
	if deps.ExactMatcher == nil {
		return nil, errors.New("exact matcher is required")
	}

	if deps.FuzzyMatcher == nil {
		return nil, errors.New("fuzzy matcher is required")
	}

	if deps.Logger == nil {
		return nil, errors.New("logger is required")
	}

	return &HybridMatcher{
		exactMatcher: deps.ExactMatcher,
		fuzzyMatcher: deps.FuzzyMatcher,
		logger:       deps.Logger,
	}, nil
}

func (matcher *HybridMatcher) Match(ctx context.Context, candidates []zw.Candidate, query string) ([]zw.Candidate, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if query == "" {
		matcher.logger.Debug("matcher decision: strategy=hybrid path=none normalized_query=%q candidates=%d matches=0 reason=empty_query", query, len(candidates))
		return nil, nil
	}

	exactMatches, err := matcher.exactMatcher.Match(ctx, candidates, query)
	if err != nil {
		return nil, err
	}

	if len(exactMatches) > 0 {
		matcher.logger.Debug("matcher decision: strategy=hybrid path=exact normalized_query=%q candidates=%d matches=%d", query, len(candidates), len(exactMatches))
		return exactMatches, nil
	}

	fuzzyMatches, err := matcher.fuzzyMatcher.Match(ctx, candidates, query)
	if err != nil {
		return nil, err
	}

	matcher.logger.Debug("matcher decision: strategy=hybrid path=exact->fuzzy normalized_query=%q candidates=%d matches=%d", query, len(candidates), len(fuzzyMatches))

	return fuzzyMatches, nil
}
