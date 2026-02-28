package match

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"github.com/apzelos/zw"
	"github.com/sahilm/fuzzy"
)

type FuzzyMatcher struct {
	logger zw.Logger
}

type FuzzyMatcherDeps struct {
	Logger zw.Logger
}

var ErrFuzzyMatcherLoggerRequired = errors.New("logger is required")

func NewFuzzyMatcher(deps FuzzyMatcherDeps) (*FuzzyMatcher, error) {
	matcher := &FuzzyMatcher{logger: deps.Logger}
	if err := matcher.validate(); err != nil {
		return nil, err
	}

	return matcher, nil
}

func (matcher *FuzzyMatcher) Match(ctx context.Context, candidates []zw.Candidate, query string) ([]zw.Candidate, error) {
	if err := matcher.validate(); err != nil {
		return nil, err
	}

	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("fuzzy match canceled before search: %w", err)
	}

	if query == "" {
		matcher.logger.Debug("matcher decision: strategy=fuzzy path=none normalized_query=%q candidates=%d matches=0 reason=empty_query", query, len(candidates))
		return nil, nil
	}

	scoredCandidates := make([]scoredCandidate, 0, len(candidates))

	for candidateIndex, candidate := range candidates {
		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("fuzzy match canceled while scanning candidates: %w", err)
		}

		candidateScore, matchedCandidate, err := bestCandidateScore(ctx, candidate, query)
		if err != nil {
			return nil, fmt.Errorf("calculate fuzzy score for candidate %q: %w", candidate.Display, err)
		}
		if !matchedCandidate {
			continue
		}

		candidate.Score = candidateScore

		scoredCandidates = append(scoredCandidates, scoredCandidate{
			candidate:  candidate,
			score:      candidateScore,
			inputOrder: candidateIndex,
		})
	}

	if len(scoredCandidates) == 0 {
		matcher.logger.Debug("matcher decision: strategy=fuzzy path=none normalized_query=%q candidates=%d matches=0 reason=no_match", query, len(candidates))
		return nil, nil
	}

	sort.SliceStable(scoredCandidates, func(leftIndex int, rightIndex int) bool {
		leftCandidate := scoredCandidates[leftIndex]
		rightCandidate := scoredCandidates[rightIndex]

		if leftCandidate.score == rightCandidate.score {
			return leftCandidate.inputOrder < rightCandidate.inputOrder
		}

		return leftCandidate.score > rightCandidate.score
	})

	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("fuzzy match canceled before sorting results: %w", err)
	}

	matches := make([]zw.Candidate, len(scoredCandidates))
	for matchIndex, candidateMatch := range scoredCandidates {
		matches[matchIndex] = candidateMatch.candidate
	}

	matcher.logger.Debug("matcher decision: strategy=fuzzy path=fuzzy normalized_query=%q candidates=%d matches=%d", query, len(candidates), len(matches))

	return matches, nil
}

func (matcher *FuzzyMatcher) validate() error {
	if matcher == nil || matcher.logger == nil {
		return ErrFuzzyMatcherLoggerRequired
	}

	return nil
}

type scoredCandidate struct {
	candidate  zw.Candidate
	score      int
	inputOrder int
}

func bestCandidateScore(ctx context.Context, candidate zw.Candidate, query string) (int, bool, error) {
	highestScore := 0
	matchedCandidate := false

	for _, term := range candidate.Terms {
		if err := ctx.Err(); err != nil {
			return 0, false, fmt.Errorf("fuzzy score canceled while scanning terms: %w", err)
		}

		termMatches := fuzzy.FindNoSort(query, []string{term.Value})
		if len(termMatches) == 0 {
			continue
		}

		termScore := termMatches[0].Score
		if !matchedCandidate || termScore > highestScore {
			highestScore = termScore
			matchedCandidate = true
		}
	}

	return highestScore, matchedCandidate, nil
}
