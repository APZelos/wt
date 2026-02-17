package match

import (
	"context"
	"errors"
	"fmt"

	"github.com/apzelos/zw"
)

type Matcher interface {
	Match(ctx context.Context, candidates []zw.Candidate, query string) ([]zw.Candidate, error)
}

type HybridMatcher struct {
	matchers []Matcher
	logger   zw.Logger
}

type HybridMatcherDeps struct {
	Matchers []Matcher
	Logger   zw.Logger
}

func NewHybridMatcher(deps HybridMatcherDeps) (*HybridMatcher, error) {
	matcher := &HybridMatcher{
		matchers: append([]Matcher(nil), deps.Matchers...),
		logger:   deps.Logger,
	}
	if err := matcher.validate(); err != nil {
		return nil, err
	}

	return matcher, nil
}

func (matcher *HybridMatcher) Match(ctx context.Context, candidates []zw.Candidate, query string) ([]zw.Candidate, error) {
	if err := matcher.validate(); err != nil {
		return nil, err
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if query == "" {
		matcher.logger.Debug("matcher decision: strategy=hybrid path=none normalized_query=%q candidates=%d matches=0 reason=empty_query", query, len(candidates))
		return nil, nil
	}

	for matcherIndex, candidateMatcher := range matcher.matchers {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		matches, err := candidateMatcher.Match(ctx, candidates, query)
		if err != nil {
			return nil, err
		}

		if len(matches) == 0 {
			continue
		}

		matcher.logger.Debug("matcher decision: strategy=hybrid selected_matcher=%d attempted=%d normalized_query=%q candidates=%d matches=%d", matcherIndex, matcherIndex+1, query, len(candidates), len(matches))
		return matches, nil
	}

	matcher.logger.Debug("matcher decision: strategy=hybrid selected_matcher=none attempted=%d normalized_query=%q candidates=%d matches=0 reason=no_match", len(matcher.matchers), query, len(candidates))

	return nil, nil
}

func (matcher *HybridMatcher) validate() error {
	if matcher == nil || matcher.logger == nil {
		return errors.New("logger is required")
	}

	if len(matcher.matchers) == 0 {
		return errors.New("at least one matcher is required")
	}

	for matcherIndex, candidateMatcher := range matcher.matchers {
		if candidateMatcher == nil {
			return fmt.Errorf("matcher at index %d is required", matcherIndex)
		}
	}

	return nil
}
