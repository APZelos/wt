package match

import (
	"context"
	"strings"

	"github.com/apzelos/zw"
)

type ExactMatcher struct{}

func NewExactMatcher() *ExactMatcher {
	return &ExactMatcher{}
}

func (m ExactMatcher) Match(ctx context.Context, candidates []zw.Candidate, query string) ([]zw.Candidate, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	normalizedQuery := strings.TrimSpace(query)
	if normalizedQuery == "" {
		return nil, nil
	}

	var matches []zw.Candidate

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	for _, candidate := range candidates {
		for _, term := range candidate.Terms {
			if strings.EqualFold(term.Value, normalizedQuery) {
				matches = append(matches, candidate)
				break
			}
		}
	}

	if len(matches) == 0 {
		return nil, nil
	}

	return matches, nil
}
