package match_test

import (
	"context"
	"testing"
	"time"

	"github.com/apzelos/wt"
	"github.com/apzelos/wt/internal/logger"
	"github.com/apzelos/wt/internal/match"
	"github.com/sahilm/fuzzy"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_FuzzyMatcher_Match(t *testing.T) {
	t.Run("should return constructor error when logger dependency is missing", func(t *testing.T) {
		fuzzyMatcher, err := match.NewFuzzyMatcher(match.FuzzyMatcherDeps{})

		require.Error(t, err)
		assert.ErrorIs(t, err, match.ErrFuzzyMatcherLoggerRequired)
		assert.Nil(t, fuzzyMatcher)
	})

	matcher := mustNewFuzzyMatcher(t)

	cloneCandidates := func(candidates []wt.Candidate) []wt.Candidate {
		if candidates == nil {
			return nil
		}

		clonedCandidates := make([]wt.Candidate, len(candidates))
		for candidateIndex, candidate := range candidates {
			clonedCandidates[candidateIndex] = candidate
			if candidate.Terms == nil {
				continue
			}

			clonedCandidates[candidateIndex].Terms = make([]wt.MatchTerm, len(candidate.Terms))
			copy(clonedCandidates[candidateIndex].Terms, candidate.Terms)
		}

		return clonedCandidates
	}

	zeroCandidateScores := func(candidates []wt.Candidate) []wt.Candidate {
		clonedCandidates := cloneCandidates(candidates)
		for candidateIndex := range clonedCandidates {
			clonedCandidates[candidateIndex].Score = 0
		}

		return clonedCandidates
	}

	highestFuzzyScore := func(candidate wt.Candidate, query string) (int, bool) {
		highestScore := 0
		matchedCandidate := false

		for _, term := range candidate.Terms {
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

		return highestScore, matchedCandidate
	}

	tests := []struct {
		name       string
		candidates []wt.Candidate
		query      string
		want       []wt.Candidate
	}{
		{
			name: "should return a single fuzzy match among multiple candidates",
			candidates: []wt.Candidate{
				{Display: "main", Terms: []wt.MatchTerm{{Value: "main", Source: wt.MatchTermSourceBranch}}},
				{Display: "my-feature", Terms: []wt.MatchTerm{{Value: "my-feature", Source: wt.MatchTermSourceBranch}}},
				{Display: "issue-482", Terms: []wt.MatchTerm{{Value: "issue-482", Source: wt.MatchTermSourceBranch}}},
			},
			query: "myf",
			want: []wt.Candidate{
				{Display: "my-feature", Terms: []wt.MatchTerm{{Value: "my-feature", Source: wt.MatchTermSourceBranch}}},
			},
		},
		{
			name: "should preserve all candidate fields when matched",
			candidates: []wt.Candidate{
				{
					Type:    wt.CandidateTypeWorktree,
					Display: "my-feature",
					Target:  "/Users/me/src/review-worktree",
					Terms: []wt.MatchTerm{
						{Value: "my-feature", Source: wt.MatchTermSourceBranch},
						{Value: "review-worktree", Source: wt.MatchTermSourceDirectory},
					},
				},
			},
			query: "rvwt",
			want: []wt.Candidate{
				{
					Type:    wt.CandidateTypeWorktree,
					Display: "my-feature",
					Target:  "/Users/me/src/review-worktree",
					Terms: []wt.MatchTerm{
						{Value: "my-feature", Source: wt.MatchTermSourceBranch},
						{Value: "review-worktree", Source: wt.MatchTermSourceDirectory},
					},
				},
			},
		},
		{
			name: "should return each candidate once when multiple terms match",
			candidates: []wt.Candidate{
				{
					Display: "my-feature",
					Target:  "/Users/me/src/review",
					Terms: []wt.MatchTerm{
						{Value: "my-feature", Source: wt.MatchTermSourceBranch},
						{Value: "my-feature-worktree", Source: wt.MatchTermSourceDirectory},
					},
				},
				{
					Display: "main",
					Target:  "/Users/me/src/main",
					Terms:   []wt.MatchTerm{{Value: "main", Source: wt.MatchTermSourceBranch}},
				},
			},
			query: "myf",
			want: []wt.Candidate{
				{
					Display: "my-feature",
					Target:  "/Users/me/src/review",
					Terms: []wt.MatchTerm{
						{Value: "my-feature", Source: wt.MatchTermSourceBranch},
						{Value: "my-feature-worktree", Source: wt.MatchTermSourceDirectory},
					},
				},
			},
		},
		{
			name: "should match case-insensitively",
			candidates: []wt.Candidate{
				{Display: "My-Feature", Terms: []wt.MatchTerm{{Value: "My-Feature", Source: wt.MatchTermSourceBranch}}},
			},
			query: "myf",
			want: []wt.Candidate{
				{Display: "My-Feature", Terms: []wt.MatchTerm{{Value: "My-Feature", Source: wt.MatchTermSourceBranch}}},
			},
		},
		{
			name: "should order matches by descending score",
			candidates: []wt.Candidate{
				{Display: "lower-score", Terms: []wt.MatchTerm{{Value: "zzzabc", Source: wt.MatchTermSourceBranch}}},
				{Display: "higher-score", Terms: []wt.MatchTerm{{Value: "abc", Source: wt.MatchTermSourceBranch}}},
			},
			query: "abc",
			want: []wt.Candidate{
				{Display: "higher-score", Terms: []wt.MatchTerm{{Value: "abc", Source: wt.MatchTermSourceBranch}}},
				{Display: "lower-score", Terms: []wt.MatchTerm{{Value: "zzzabc", Source: wt.MatchTermSourceBranch}}},
			},
		},
		{
			name: "should preserve input order when scores tie",
			candidates: []wt.Candidate{
				{Display: "first", Terms: []wt.MatchTerm{{Value: "abc", Source: wt.MatchTermSourceBranch}}},
				{Display: "second", Terms: []wt.MatchTerm{{Value: "abc", Source: wt.MatchTermSourceDirectory}}},
			},
			query: "abc",
			want: []wt.Candidate{
				{Display: "first", Terms: []wt.MatchTerm{{Value: "abc", Source: wt.MatchTermSourceBranch}}},
				{Display: "second", Terms: []wt.MatchTerm{{Value: "abc", Source: wt.MatchTermSourceDirectory}}},
			},
		},
		{
			name: "should return nil when no candidate matches",
			candidates: []wt.Candidate{
				{Display: "main", Terms: []wt.MatchTerm{{Value: "main", Source: wt.MatchTermSourceBranch}}},
				{Display: "release-2026-02", Terms: []wt.MatchTerm{{Value: "release-2026-02", Source: wt.MatchTermSourceBranch}}},
			},
			query: "xyz",
			want:  nil,
		},
		{
			name:       "should return nil when candidate slice is empty",
			candidates: []wt.Candidate{},
			query:      "myf",
			want:       nil,
		},
		{
			name:       "should return nil when candidate slice is nil",
			candidates: nil,
			query:      "myf",
			want:       nil,
		},
		{
			name:       "should return nil when query is empty",
			candidates: []wt.Candidate{{Display: "my-feature", Terms: []wt.MatchTerm{{Value: "my-feature", Source: wt.MatchTermSourceBranch}}}},
			query:      "",
			want:       nil,
		},
		{
			name: "should return nil when candidate has no terms",
			candidates: []wt.Candidate{
				{Display: "my-feature", Target: "/Users/me/src/review"},
			},
			query: "myf",
			want:  nil,
		},
		{
			name:       "should match against terms and not target",
			candidates: []wt.Candidate{{Display: "my-feature", Target: "/Users/me/src/wt-main", Terms: []wt.MatchTerm{{Value: "my-feature", Source: wt.MatchTermSourceBranch}}}},
			query:      "wtm",
			want:       nil,
		},
		{
			name:       "should assume query input is already normalized",
			candidates: []wt.Candidate{{Display: "my-feature", Terms: []wt.MatchTerm{{Value: "my-feature", Source: wt.MatchTermSourceBranch}}}},
			query:      " myf ",
			want:       nil,
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			candidates := cloneCandidates(testCase.candidates)
			originalCandidates := cloneCandidates(testCase.candidates)

			got, err := matcher.Match(context.Background(), candidates, testCase.query)

			assert.NoError(t, err)
			assert.Equal(t, zeroCandidateScores(testCase.want), zeroCandidateScores(got))
			for _, candidate := range got {
				expectedScore, matchedCandidate := highestFuzzyScore(candidate, testCase.query)
				assert.True(t, matchedCandidate)
				assert.Equal(t, expectedScore, candidate.Score)
			}
			assert.Equal(t, originalCandidates, candidates)
		})
	}

	contextTests := []struct {
		name       string
		ctxFactory func(t *testing.T) context.Context
		wantErr    error
	}{
		{
			name: "should return context canceled when context is canceled before matching",
			ctxFactory: func(t *testing.T) context.Context {
				ctx, cancel := context.WithCancel(context.Background())
				cancel()

				return ctx
			},
			wantErr: context.Canceled,
		},
		{
			name: "should return deadline exceeded when context deadline is exceeded before matching",
			ctxFactory: func(t *testing.T) context.Context {
				ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-1*time.Second))
				t.Cleanup(cancel)

				return ctx
			},
			wantErr: context.DeadlineExceeded,
		},
	}

	for _, testCase := range contextTests {
		t.Run(testCase.name, func(t *testing.T) {
			ctx := testCase.ctxFactory(t)

			got, err := matcher.Match(ctx, []wt.Candidate{{Terms: []wt.MatchTerm{{Value: "my-feature", Source: wt.MatchTermSourceBranch}}}}, "myf")

			assert.ErrorIs(t, err, testCase.wantErr)
			assert.Nil(t, got)
		})
	}
}

func mustNewFuzzyMatcher(t *testing.T) *match.FuzzyMatcher {
	t.Helper()

	fuzzyMatcher, err := match.NewFuzzyMatcher(match.FuzzyMatcherDeps{Logger: logger.NewNoop()})
	require.NoError(t, err)

	return fuzzyMatcher
}
