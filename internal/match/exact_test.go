package match_test

import (
	"context"
	"testing"
	"time"

	"github.com/apzelos/wt"
	"github.com/apzelos/wt/internal/logger"
	"github.com/apzelos/wt/internal/match"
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

	cloneCandidates := func(candidates []wt.Candidate) []wt.Candidate {
		if candidates == nil {
			return nil
		}

		cloned := make([]wt.Candidate, len(candidates))
		for i, candidate := range candidates {
			cloned[i] = candidate
			if candidate.Terms == nil {
				continue
			}

			cloned[i].Terms = make([]wt.MatchTerm, len(candidate.Terms))
			copy(cloned[i].Terms, candidate.Terms)
		}

		return cloned
	}

	zeroCandidateScores := func(candidates []wt.Candidate) []wt.Candidate {
		clonedCandidates := cloneCandidates(candidates)
		for candidateIndex := range clonedCandidates {
			clonedCandidates[candidateIndex].Score = 0
		}

		return clonedCandidates
	}

	tests := []struct {
		name       string
		candidates []wt.Candidate
		query      string
		want       []wt.Candidate
	}{
		{
			name: "should return a single match among multiple candidates",
			candidates: []wt.Candidate{
				{Display: "main", Terms: []wt.MatchTerm{{Value: "main", Source: wt.MatchTermSourceBranch}}},
				{Display: "my-feature", Terms: []wt.MatchTerm{{Value: "my-feature", Source: wt.MatchTermSourceBranch}}},
				{Display: "issue-482", Terms: []wt.MatchTerm{{Value: "issue-482", Source: wt.MatchTermSourceBranch}}},
			},
			query: "my-feature",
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
					Target:  "/Users/me/src/review",
					Terms: []wt.MatchTerm{
						{Value: "my-feature", Source: wt.MatchTermSourceBranch},
						{Value: "review", Source: wt.MatchTermSourceDirectory},
					},
				},
			},
			query: "review",
			want: []wt.Candidate{
				{
					Type:    wt.CandidateTypeWorktree,
					Display: "my-feature",
					Target:  "/Users/me/src/review",
					Terms: []wt.MatchTerm{
						{Value: "my-feature", Source: wt.MatchTermSourceBranch},
						{Value: "review", Source: wt.MatchTermSourceDirectory},
					},
				},
			},
		},
		{
			name: "should return all candidates when multiple terms match",
			candidates: []wt.Candidate{
				{
					Display: "my-feature-a",
					Target:  "/Users/me/src/review-a",
					Terms: []wt.MatchTerm{
						{Value: "my-feature-a", Source: wt.MatchTermSourceBranch},
						{Value: "review", Source: wt.MatchTermSourceDirectory},
					},
				},
				{
					Display: "my-feature-b",
					Target:  "/Users/me/src/review-b",
					Terms: []wt.MatchTerm{
						{Value: "my-feature-b", Source: wt.MatchTermSourceBranch},
						{Value: "review", Source: wt.MatchTermSourceDirectory},
					},
				},
			},
			query: "review",
			want: []wt.Candidate{
				{
					Display: "my-feature-a",
					Target:  "/Users/me/src/review-a",
					Terms: []wt.MatchTerm{
						{Value: "my-feature-a", Source: wt.MatchTermSourceBranch},
						{Value: "review", Source: wt.MatchTermSourceDirectory},
					},
				},
				{
					Display: "my-feature-b",
					Target:  "/Users/me/src/review-b",
					Terms: []wt.MatchTerm{
						{Value: "my-feature-b", Source: wt.MatchTermSourceBranch},
						{Value: "review", Source: wt.MatchTermSourceDirectory},
					},
				},
			},
		},
		{
			name: "should match case-insensitively",
			candidates: []wt.Candidate{
				{Display: "My-Feature", Terms: []wt.MatchTerm{{Value: "My-Feature", Source: wt.MatchTermSourceBranch}}},
			},
			query: "my-feature",
			want: []wt.Candidate{
				{Display: "My-Feature", Terms: []wt.MatchTerm{{Value: "My-Feature", Source: wt.MatchTermSourceBranch}}},
			},
		},
		{
			name: "should preserve input order when multiple candidates match",
			candidates: []wt.Candidate{
				{Display: "my-feature-b", Target: "/Users/me/src/review-b", Terms: []wt.MatchTerm{{Value: "review", Source: wt.MatchTermSourceDirectory}}},
				{Display: "my-feature-a", Target: "/Users/me/src/review-a", Terms: []wt.MatchTerm{{Value: "review", Source: wt.MatchTermSourceDirectory}}},
			},
			query: "review",
			want: []wt.Candidate{
				{Display: "my-feature-b", Target: "/Users/me/src/review-b", Terms: []wt.MatchTerm{{Value: "review", Source: wt.MatchTermSourceDirectory}}},
				{Display: "my-feature-a", Target: "/Users/me/src/review-a", Terms: []wt.MatchTerm{{Value: "review", Source: wt.MatchTermSourceDirectory}}},
			},
		},
		{
			name: "should return nil when no candidate matches",
			candidates: []wt.Candidate{
				{Display: "main", Terms: []wt.MatchTerm{{Value: "main", Source: wt.MatchTermSourceBranch}}},
				{Display: "release-2026-02", Terms: []wt.MatchTerm{{Value: "release-2026-02", Source: wt.MatchTermSourceBranch}}},
			},
			query: "my-feature",
			want:  nil,
		},
		{
			name:       "should return nil when candidate slice is empty",
			candidates: []wt.Candidate{},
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
			candidates: []wt.Candidate{{Display: "my-feature", Terms: []wt.MatchTerm{{Value: "my-feature", Source: wt.MatchTermSourceBranch}}}},
			query:      "",
			want:       nil,
		},
		{
			name:       "should return nil when query is a partial term match",
			candidates: []wt.Candidate{{Display: "my-feature-v2", Terms: []wt.MatchTerm{{Value: "my-feature-v2", Source: wt.MatchTermSourceBranch}}}},
			query:      "my-feature",
			want:       nil,
		},
		{
			name:       "should return nil when query is a superset of candidate term",
			candidates: []wt.Candidate{{Display: "my-feature", Terms: []wt.MatchTerm{{Value: "my-feature", Source: wt.MatchTermSourceBranch}}}},
			query:      "my-feature-v2",
			want:       nil,
		},
		{
			name: "should return nil when candidate has no terms",
			candidates: []wt.Candidate{
				{Display: "my-feature", Target: "/Users/me/src/review"},
			},
			query: "my-feature",
			want:  nil,
		},
		{
			name:       "should match against terms and not target",
			candidates: []wt.Candidate{{Display: "my-feature", Target: "/Users/me/src/wt-main", Terms: []wt.MatchTerm{{Value: "my-feature", Source: wt.MatchTermSourceBranch}}}},
			query:      "wt-main",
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

			got, err := matcher.Match(ctx, []wt.Candidate{{Terms: []wt.MatchTerm{{Value: "my-feature", Source: wt.MatchTermSourceBranch}}}}, "my-feature")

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
