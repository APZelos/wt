package match

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/apzelos/wt"
)

type ExactMatcher struct {
	logger wt.Logger
}

type ExactMatcherDeps struct {
	Logger wt.Logger
}

var ErrExactMatcherLoggerRequired = errors.New("logger is required")

func NewExactMatcher(deps ExactMatcherDeps) (*ExactMatcher, error) {
	matcher := &ExactMatcher{logger: deps.Logger}
	if err := matcher.validate(); err != nil {
		return nil, err
	}

	return matcher, nil
}

func (matcher *ExactMatcher) Match(ctx context.Context, candidates []wt.Candidate, query string) ([]wt.Candidate, error) {
	if err := matcher.validate(); err != nil {
		return nil, err
	}

	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("exact match canceled before search: %w", err)
	}

	normalizedQuery := strings.TrimSpace(query)
	if normalizedQuery == "" {
		matcher.logger.Debug("matcher decision: strategy=exact path=none normalized_query=%q candidates=%d matches=0 reason=empty_query", normalizedQuery, len(candidates))
		return nil, nil
	}

	var matches []wt.Candidate

	for _, candidate := range candidates {
		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("exact match canceled while scanning candidates: %w", err)
		}

		for _, term := range candidate.Terms {
			if strings.EqualFold(term.Value, normalizedQuery) {
				candidate.Score = 1
				matches = append(matches, candidate)
				break
			}
		}
	}

	if len(matches) == 0 {
		matcher.logger.Debug("matcher decision: strategy=exact path=none normalized_query=%q candidates=%d matches=0 reason=no_match", normalizedQuery, len(candidates))
		return nil, nil
	}

	matcher.logger.Debug("matcher decision: strategy=exact path=exact normalized_query=%q candidates=%d matches=%d", normalizedQuery, len(candidates), len(matches))

	return matches, nil
}

func (matcher *ExactMatcher) validate() error {
	if matcher == nil || matcher.logger == nil {
		return ErrExactMatcherLoggerRequired
	}

	return nil
}
