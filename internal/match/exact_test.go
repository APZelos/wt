package match_test

import (
	"context"
	"testing"
	"time"

	"github.com/apzelos/zw"
	"github.com/apzelos/zw/internal/match"
	"github.com/stretchr/testify/assert"
)

func Test_ExactMatcher_Match(t *testing.T) {
	matcher := match.ExactMatcher{}

	cloneCandidates := func(candidates []zw.Candidate) []zw.Candidate {
		if candidates == nil {
			return nil
		}

		cloned := make([]zw.Candidate, len(candidates))
		copy(cloned, candidates)

		return cloned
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
				{Name: "main"},
				{Name: "my-feature"},
				{Name: "issue-482"},
			},
			query: "my-feature",
			want:  []zw.Candidate{{Name: "my-feature"}},
		},
		{
			name: "should preserve all candidate fields when matched",
			candidates: []zw.Candidate{
				{
					Type: zw.CandidateTypeWorktree,
					Name: "my-feature",
					Ref:  "/Users/me/src/zw-my-feature",
				},
			},
			query: "my-feature",
			want: []zw.Candidate{
				{
					Type: zw.CandidateTypeWorktree,
					Name: "my-feature",
					Ref:  "/Users/me/src/zw-my-feature",
				},
			},
		},
		{
			name: "should return all candidates when multiple names match",
			candidates: []zw.Candidate{
				{Name: "my-feature", Ref: "/Users/me/src/zw-my-feature-a"},
				{Name: "my-feature", Ref: "/Users/me/src/zw-my-feature-b"},
			},
			query: "my-feature",
			want: []zw.Candidate{
				{Name: "my-feature", Ref: "/Users/me/src/zw-my-feature-a"},
				{Name: "my-feature", Ref: "/Users/me/src/zw-my-feature-b"},
			},
		},
		{
			name:       "should match case-insensitively",
			candidates: []zw.Candidate{{Name: "My-Feature"}},
			query:      "my-feature",
			want:       []zw.Candidate{{Name: "My-Feature"}},
		},
		{
			name: "should preserve input order when multiple candidates match",
			candidates: []zw.Candidate{
				{Name: "my-feature", Ref: "/Users/me/src/zw-my-feature-b"},
				{Name: "my-feature", Ref: "/Users/me/src/zw-my-feature-a"},
			},
			query: "my-feature",
			want: []zw.Candidate{
				{Name: "my-feature", Ref: "/Users/me/src/zw-my-feature-b"},
				{Name: "my-feature", Ref: "/Users/me/src/zw-my-feature-a"},
			},
		},
		{
			name: "should return nil when no candidate matches",
			candidates: []zw.Candidate{
				{Name: "main"},
				{Name: "release-2026-02"},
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
			candidates: []zw.Candidate{{Name: "my-feature"}},
			query:      "",
			want:       nil,
		},
		{
			name:       "should return nil when query is a partial name match",
			candidates: []zw.Candidate{{Name: "my-feature-v2"}},
			query:      "my-feature",
			want:       nil,
		},
		{
			name:       "should return nil when query is a superset of candidate name",
			candidates: []zw.Candidate{{Name: "my-feature"}},
			query:      "my-feature-v2",
			want:       nil,
		},
		{
			name:       "should match against Name and not Ref",
			candidates: []zw.Candidate{{Name: "my-feature", Ref: "/Users/me/src/zw-main"}},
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
			assert.Equal(t, tt.want, got)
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

			got, err := matcher.Match(ctx, []zw.Candidate{{Name: "my-feature"}}, "my-feature")

			assert.ErrorIs(t, err, tt.wantErr)
			assert.Nil(t, got)
		})
	}
}
