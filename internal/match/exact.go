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

	if query == "" {
		return nil, nil
	}

	var matches []zw.Candidate

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	for _, candidate := range candidates {
		if strings.EqualFold(candidate.Name, query) {
			matches = append(matches, candidate)
		}
	}

	if len(matches) == 0 {
		return nil, nil
	}

	return matches, nil
}
