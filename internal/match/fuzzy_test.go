package match_test

import (
	"context"
	"testing"
	"time"

	"github.com/apzelos/zw"
	"github.com/apzelos/zw/internal/logger"
	"github.com/apzelos/zw/internal/match"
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

	cloneCandidates := func(candidates []zw.Candidate) []zw.Candidate {
		if candidates == nil {
			return nil
		}

		clonedCandidates := make([]zw.Candidate, len(candidates))
		for candidateIndex, candidate := range candidates {
			clonedCandidates[candidateIndex] = candidate
			if candidate.Terms == nil {
				continue
			}

			clonedCandidates[candidateIndex].Terms = make([]zw.MatchTerm, len(candidate.Terms))
			copy(clonedCandidates[candidateIndex].Terms, candidate.Terms)
		}

		return clonedCandidates
	}

	zeroCandidateScores := func(candidates []zw.Candidate) []zw.Candidate {
		clonedCandidates := cloneCandidates(candidates)
		for candidateIndex := range clonedCandidates {
			clonedCandidates[candidateIndex].Score = 0
		}

		return clonedCandidates
	}

	highestFuzzyScore := func(candidate zw.Candidate, query string) (int, bool) {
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
		candidates []zw.Candidate
		query      string
		want       []zw.Candidate
	}{
		{
			name: "should return a single fuzzy match among multiple candidates",
			candidates: []zw.Candidate{
				{Display: "main", Terms: []zw.MatchTerm{{Value: "main", Source: zw.MatchTermSourceBranch}}},
				{Display: "my-feature", Terms: []zw.MatchTerm{{Value: "my-feature", Source: zw.MatchTermSourceBranch}}},
				{Display: "issue-482", Terms: []zw.MatchTerm{{Value: "issue-482", Source: zw.MatchTermSourceBranch}}},
			},
			query: "myf",
			want: []zw.Candidate{
				{Display: "my-feature", Terms: []zw.MatchTerm{{Value: "my-feature", Source: zw.MatchTermSourceBranch}}},
			},
		},
		{
			name: "should preserve all candidate fields when matched",
			candidates: []zw.Candidate{
				{
					Type:    zw.CandidateTypeWorktree,
					Display: "my-feature",
					Target:  "/Users/me/src/review-worktree",
					Terms: []zw.MatchTerm{
						{Value: "my-feature", Source: zw.MatchTermSourceBranch},
						{Value: "review-worktree", Source: zw.MatchTermSourceDirectory},
					},
				},
			},
			query: "rvwt",
			want: []zw.Candidate{
				{
					Type:    zw.CandidateTypeWorktree,
					Display: "my-feature",
					Target:  "/Users/me/src/review-worktree",
					Terms: []zw.MatchTerm{
						{Value: "my-feature", Source: zw.MatchTermSourceBranch},
						{Value: "review-worktree", Source: zw.MatchTermSourceDirectory},
					},
				},
			},
		},
		{
			name: "should return each candidate once when multiple terms match",
			candidates: []zw.Candidate{
				{
					Display: "my-feature",
					Target:  "/Users/me/src/review",
					Terms: []zw.MatchTerm{
						{Value: "my-feature", Source: zw.MatchTermSourceBranch},
						{Value: "my-feature-worktree", Source: zw.MatchTermSourceDirectory},
					},
				},
				{
					Display: "main",
					Target:  "/Users/me/src/main",
					Terms:   []zw.MatchTerm{{Value: "main", Source: zw.MatchTermSourceBranch}},
				},
			},
			query: "myf",
			want: []zw.Candidate{
				{
					Display: "my-feature",
					Target:  "/Users/me/src/review",
					Terms: []zw.MatchTerm{
						{Value: "my-feature", Source: zw.MatchTermSourceBranch},
						{Value: "my-feature-worktree", Source: zw.MatchTermSourceDirectory},
					},
				},
			},
		},
		{
			name: "should match case-insensitively",
			candidates: []zw.Candidate{
				{Display: "My-Feature", Terms: []zw.MatchTerm{{Value: "My-Feature", Source: zw.MatchTermSourceBranch}}},
			},
			query: "myf",
			want: []zw.Candidate{
				{Display: "My-Feature", Terms: []zw.MatchTerm{{Value: "My-Feature", Source: zw.MatchTermSourceBranch}}},
			},
		},
		{
			name: "should order matches by descending score",
			candidates: []zw.Candidate{
				{Display: "lower-score", Terms: []zw.MatchTerm{{Value: "zzzabc", Source: zw.MatchTermSourceBranch}}},
				{Display: "higher-score", Terms: []zw.MatchTerm{{Value: "abc", Source: zw.MatchTermSourceBranch}}},
			},
			query: "abc",
			want: []zw.Candidate{
				{Display: "higher-score", Terms: []zw.MatchTerm{{Value: "abc", Source: zw.MatchTermSourceBranch}}},
				{Display: "lower-score", Terms: []zw.MatchTerm{{Value: "zzzabc", Source: zw.MatchTermSourceBranch}}},
			},
		},
		{
			name: "should preserve input order when scores tie",
			candidates: []zw.Candidate{
				{Display: "first", Terms: []zw.MatchTerm{{Value: "abc", Source: zw.MatchTermSourceBranch}}},
				{Display: "second", Terms: []zw.MatchTerm{{Value: "abc", Source: zw.MatchTermSourceDirectory}}},
			},
			query: "abc",
			want: []zw.Candidate{
				{Display: "first", Terms: []zw.MatchTerm{{Value: "abc", Source: zw.MatchTermSourceBranch}}},
				{Display: "second", Terms: []zw.MatchTerm{{Value: "abc", Source: zw.MatchTermSourceDirectory}}},
			},
		},
		{
			name: "should return nil when no candidate matches",
			candidates: []zw.Candidate{
				{Display: "main", Terms: []zw.MatchTerm{{Value: "main", Source: zw.MatchTermSourceBranch}}},
				{Display: "release-2026-02", Terms: []zw.MatchTerm{{Value: "release-2026-02", Source: zw.MatchTermSourceBranch}}},
			},
			query: "xyz",
			want:  nil,
		},
		{
			name:       "should return nil when candidate slice is empty",
			candidates: []zw.Candidate{},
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
			candidates: []zw.Candidate{{Display: "my-feature", Terms: []zw.MatchTerm{{Value: "my-feature", Source: zw.MatchTermSourceBranch}}}},
			query:      "",
			want:       nil,
		},
		{
			name: "should return nil when candidate has no terms",
			candidates: []zw.Candidate{
				{Display: "my-feature", Target: "/Users/me/src/review"},
			},
			query: "myf",
			want:  nil,
		},
		{
			name:       "should match against terms and not target",
			candidates: []zw.Candidate{{Display: "my-feature", Target: "/Users/me/src/zw-main", Terms: []zw.MatchTerm{{Value: "my-feature", Source: zw.MatchTermSourceBranch}}}},
			query:      "zwm",
			want:       nil,
		},
		{
			name:       "should assume query input is already normalized",
			candidates: []zw.Candidate{{Display: "my-feature", Terms: []zw.MatchTerm{{Value: "my-feature", Source: zw.MatchTermSourceBranch}}}},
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

			got, err := matcher.Match(ctx, []zw.Candidate{{Terms: []zw.MatchTerm{{Value: "my-feature", Source: zw.MatchTermSourceBranch}}}}, "myf")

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
