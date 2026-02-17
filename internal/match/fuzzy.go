package match

import (
	"context"
	"sort"

	"github.com/apzelos/zw"
	"github.com/sahilm/fuzzy"
)

type FuzzyMatcher struct{}

func NewFuzzyMatcher() *FuzzyMatcher {
	return &FuzzyMatcher{}
}

func (matcher FuzzyMatcher) Match(ctx context.Context, candidates []zw.Candidate, query string) ([]zw.Candidate, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if query == "" {
		return nil, nil
	}

	scoredCandidates := make([]scoredCandidate, 0, len(candidates))

	for candidateIndex, candidate := range candidates {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		candidateScore, matchedCandidate, err := bestCandidateScore(ctx, candidate, query)
		if err != nil {
			return nil, err
		}
		if !matchedCandidate {
			continue
		}

		scoredCandidates = append(scoredCandidates, scoredCandidate{
			candidate:  candidate,
			score:      candidateScore,
			inputOrder: candidateIndex,
		})
	}

	if len(scoredCandidates) == 0 {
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
		return nil, err
	}

	matches := make([]zw.Candidate, len(scoredCandidates))
	for matchIndex, candidateMatch := range scoredCandidates {
		matches[matchIndex] = candidateMatch.candidate
	}

	return matches, nil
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
			return 0, false, err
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
