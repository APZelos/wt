package match_test

import (
	"context"
	"testing"
	"time"

	"github.com/apzelos/zw"
	"github.com/apzelos/zw/internal/logger"
	"github.com/apzelos/zw/internal/match"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_ExactMatcher_Match(t *testing.T) {
	t.Run("should return constructor error when logger dependency is missing", func(t *testing.T) {
		exactMatcher, err := match.NewExactMatcher(match.ExactMatcherDeps{})

		require.Error(t, err)
		assert.ErrorIs(t, err, match.ErrExactMatcherLoggerRequired)
		assert.Nil(t, exactMatcher)
	})

	matcher := mustNewExactMatcher(t)

	cloneCandidates := func(candidates []zw.Candidate) []zw.Candidate {
		if candidates == nil {
			return nil
		}

		cloned := make([]zw.Candidate, len(candidates))
		for i, candidate := range candidates {
			cloned[i] = candidate
			if candidate.Terms == nil {
				continue
			}

			cloned[i].Terms = make([]zw.MatchTerm, len(candidate.Terms))
			copy(cloned[i].Terms, candidate.Terms)
		}

		return cloned
	}

	zeroCandidateScores := func(candidates []zw.Candidate) []zw.Candidate {
		clonedCandidates := cloneCandidates(candidates)
		for candidateIndex := range clonedCandidates {
			clonedCandidates[candidateIndex].Score = 0
		}

		return clonedCandidates
	}

	tests := []struct {
		name       string
		candidates []zw.Candidate
		query      string
		want       []zw.Candidate
	}{
		{
			name: "should return a single match among multiple candidates",
			candidates: []zw.Candidate{
				{Display: "main", Terms: []zw.MatchTerm{{Value: "main", Source: zw.MatchTermSourceBranch}}},
				{Display: "my-feature", Terms: []zw.MatchTerm{{Value: "my-feature", Source: zw.MatchTermSourceBranch}}},
				{Display: "issue-482", Terms: []zw.MatchTerm{{Value: "issue-482", Source: zw.MatchTermSourceBranch}}},
			},
			query: "my-feature",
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
					Target:  "/Users/me/src/review",
					Terms: []zw.MatchTerm{
						{Value: "my-feature", Source: zw.MatchTermSourceBranch},
						{Value: "review", Source: zw.MatchTermSourceDirectory},
					},
				},
			},
			query: "review",
			want: []zw.Candidate{
				{
					Type:    zw.CandidateTypeWorktree,
					Display: "my-feature",
					Target:  "/Users/me/src/review",
					Terms: []zw.MatchTerm{
						{Value: "my-feature", Source: zw.MatchTermSourceBranch},
						{Value: "review", Source: zw.MatchTermSourceDirectory},
					},
				},
			},
		},
		{
			name: "should return all candidates when multiple terms match",
			candidates: []zw.Candidate{
				{
					Display: "my-feature-a",
					Target:  "/Users/me/src/review-a",
					Terms: []zw.MatchTerm{
						{Value: "my-feature-a", Source: zw.MatchTermSourceBranch},
						{Value: "review", Source: zw.MatchTermSourceDirectory},
					},
				},
				{
					Display: "my-feature-b",
					Target:  "/Users/me/src/review-b",
					Terms: []zw.MatchTerm{
						{Value: "my-feature-b", Source: zw.MatchTermSourceBranch},
						{Value: "review", Source: zw.MatchTermSourceDirectory},
					},
				},
			},
			query: "review",
			want: []zw.Candidate{
				{
					Display: "my-feature-a",
					Target:  "/Users/me/src/review-a",
					Terms: []zw.MatchTerm{
						{Value: "my-feature-a", Source: zw.MatchTermSourceBranch},
						{Value: "review", Source: zw.MatchTermSourceDirectory},
					},
				},
				{
					Display: "my-feature-b",
					Target:  "/Users/me/src/review-b",
					Terms: []zw.MatchTerm{
						{Value: "my-feature-b", Source: zw.MatchTermSourceBranch},
						{Value: "review", Source: zw.MatchTermSourceDirectory},
					},
				},
			},
		},
		{
			name: "should match case-insensitively",
			candidates: []zw.Candidate{
				{Display: "My-Feature", Terms: []zw.MatchTerm{{Value: "My-Feature", Source: zw.MatchTermSourceBranch}}},
			},
			query: "my-feature",
			want: []zw.Candidate{
				{Display: "My-Feature", Terms: []zw.MatchTerm{{Value: "My-Feature", Source: zw.MatchTermSourceBranch}}},
			},
		},
		{
			name: "should preserve input order when multiple candidates match",
			candidates: []zw.Candidate{
				{Display: "my-feature-b", Target: "/Users/me/src/review-b", Terms: []zw.MatchTerm{{Value: "review", Source: zw.MatchTermSourceDirectory}}},
				{Display: "my-feature-a", Target: "/Users/me/src/review-a", Terms: []zw.MatchTerm{{Value: "review", Source: zw.MatchTermSourceDirectory}}},
			},
			query: "review",
			want: []zw.Candidate{
				{Display: "my-feature-b", Target: "/Users/me/src/review-b", Terms: []zw.MatchTerm{{Value: "review", Source: zw.MatchTermSourceDirectory}}},
				{Display: "my-feature-a", Target: "/Users/me/src/review-a", Terms: []zw.MatchTerm{{Value: "review", Source: zw.MatchTermSourceDirectory}}},
			},
		},
		{
			name: "should return nil when no candidate matches",
			candidates: []zw.Candidate{
				{Display: "main", Terms: []zw.MatchTerm{{Value: "main", Source: zw.MatchTermSourceBranch}}},
				{Display: "release-2026-02", Terms: []zw.MatchTerm{{Value: "release-2026-02", Source: zw.MatchTermSourceBranch}}},
			},
			query: "my-feature",
			want:  nil,
		},
		{
			name:       "should return nil when candidate slice is empty",
			candidates: []zw.Candidate{},
			query:      "my-feature",
			want:       nil,
		},
		{
			name:       "should return nil when candidate slice is nil",
			candidates: nil,
			query:      "my-feature",
			want:       nil,
		},
		{
			name:       "should return nil when query is empty",
			candidates: []zw.Candidate{{Display: "my-feature", Terms: []zw.MatchTerm{{Value: "my-feature", Source: zw.MatchTermSourceBranch}}}},
			query:      "",
			want:       nil,
		},
		{
			name:       "should return nil when query is a partial term match",
			candidates: []zw.Candidate{{Display: "my-feature-v2", Terms: []zw.MatchTerm{{Value: "my-feature-v2", Source: zw.MatchTermSourceBranch}}}},
			query:      "my-feature",
			want:       nil,
		},
		{
			name:       "should return nil when query is a superset of candidate term",
			candidates: []zw.Candidate{{Display: "my-feature", Terms: []zw.MatchTerm{{Value: "my-feature", Source: zw.MatchTermSourceBranch}}}},
			query:      "my-feature-v2",
			want:       nil,
		},
		{
			name: "should return nil when candidate has no terms",
			candidates: []zw.Candidate{
				{Display: "my-feature", Target: "/Users/me/src/review"},
			},
			query: "my-feature",
			want:  nil,
		},
		{
			name:       "should match against terms and not target",
			candidates: []zw.Candidate{{Display: "my-feature", Target: "/Users/me/src/zw-main", Terms: []zw.MatchTerm{{Value: "my-feature", Source: zw.MatchTermSourceBranch}}}},
			query:      "zw-main",
			want:       nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			candidates := cloneCandidates(tt.candidates)
			originalCandidates := cloneCandidates(tt.candidates)

			got, err := matcher.Match(context.Background(), candidates, tt.query)

			assert.NoError(t, err)
			assert.Equal(t, zeroCandidateScores(tt.want), zeroCandidateScores(got))
			for _, candidate := range got {
				assert.Equal(t, 1, candidate.Score)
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

	for _, tt := range contextTests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := tt.ctxFactory(t)

			got, err := matcher.Match(ctx, []zw.Candidate{{Terms: []zw.MatchTerm{{Value: "my-feature", Source: zw.MatchTermSourceBranch}}}}, "my-feature")

			assert.ErrorIs(t, err, tt.wantErr)
			assert.Nil(t, got)
		})
	}
}

func mustNewExactMatcher(t *testing.T) *match.ExactMatcher {
	t.Helper()

	exactMatcher, err := match.NewExactMatcher(match.ExactMatcherDeps{Logger: logger.NewNoop()})
	require.NoError(t, err)

	return exactMatcher
}
