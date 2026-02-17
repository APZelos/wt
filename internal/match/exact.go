package match

import (
	"context"
	"errors"
	"strings"

	"github.com/apzelos/zw"
)

type ExactMatcher struct {
	logger zw.Logger
}

type ExactMatcherDeps struct {
	Logger zw.Logger
}

func NewExactMatcher(deps ExactMatcherDeps) (*ExactMatcher, error) {
	matcher := &ExactMatcher{logger: deps.Logger}
	if err := matcher.validate(); err != nil {
		return nil, err
	}

	return matcher, nil
}

func (matcher *ExactMatcher) Match(ctx context.Context, candidates []zw.Candidate, query string) ([]zw.Candidate, error) {
	if err := matcher.validate(); err != nil {
		return nil, err
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	normalizedQuery := strings.TrimSpace(query)
	if normalizedQuery == "" {
		matcher.logger.Debug("matcher decision: strategy=exact path=none normalized_query=%q candidates=%d matches=0 reason=empty_query", normalizedQuery, len(candidates))
		return nil, nil
	}

	var matches []zw.Candidate

	for _, candidate := range candidates {
		if err := ctx.Err(); err != nil {
			return nil, err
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
		return errors.New("logger is required")
	}

	return nil
}
