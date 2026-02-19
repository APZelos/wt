package command_test

import (
	"context"
	"errors"
	"testing"

	"github.com/apzelos/zw"
	"github.com/apzelos/zw/internal/command"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_NewRootHandler(t *testing.T) {
	t.Run("should return constructor error when candidate listers dependency is missing", func(t *testing.T) {
		handler, err := command.NewRootHandler(command.RootHandlerDeps{Matcher: &stubRootMatcher{}})

		require.Error(t, err)
		assert.ErrorContains(t, err, "candidate listers are required")
		assert.Nil(t, handler)
	})

	t.Run("should return constructor error when matcher dependency is missing", func(t *testing.T) {
		handler, err := command.NewRootHandler(command.RootHandlerDeps{
			CandidateListers: []command.CandidateLister{stubCandidateListFunc(nil, nil, nil)},
		})

		require.Error(t, err)
		assert.ErrorContains(t, err, "matcher is required")
		assert.Nil(t, handler)
	})
}

func Test_RootHandler_Handle(t *testing.T) {
	t.Run("should return error when normalized query is empty", func(t *testing.T) {
		handler := mustNewRootHandler(t, command.RootHandlerDeps{
			CandidateListers: []command.CandidateLister{stubCandidateListFunc(nil, nil, nil)},
			Matcher:          &stubRootMatcher{},
		})

		target, err := handler.Handle(t.Context(), "   ")

		require.Error(t, err)
		assert.ErrorContains(t, err, "query cannot be empty")
		assert.Empty(t, target)
	})

	t.Run("should return context cancellation error without invoking candidate list functions when context is cancelled", func(t *testing.T) {
		wasCalled := false
		handler := mustNewRootHandler(t, command.RootHandlerDeps{
			CandidateListers: []command.CandidateLister{stubCandidateListFunc(nil, nil, &wasCalled)},
			Matcher:          &stubRootMatcher{},
		})

		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		target, err := handler.Handle(ctx, "main")

		require.Error(t, err)
		assert.ErrorIs(t, err, context.Canceled)
		assert.Empty(t, target)
		assert.False(t, wasCalled)
	})

	t.Run("should return clear error when candidate lister for a source is nil", func(t *testing.T) {
		handler := mustNewRootHandler(t, command.RootHandlerDeps{
			CandidateListers: []command.CandidateLister{nil},
			Matcher:          &stubRootMatcher{},
		})

		target, err := handler.Handle(t.Context(), "main")

		require.Error(t, err)
		assert.ErrorContains(t, err, "candidate lister for source #1 is nil")
		assert.Empty(t, target)
	})

	t.Run("should return listing error when candidate listing fails", func(t *testing.T) {
		listingErr := errors.New("git error")
		firstSourceCalled := false
		secondSourceCalled := false

		handler := mustNewRootHandler(t, command.RootHandlerDeps{
			CandidateListers: []command.CandidateLister{
				stubCandidateListFunc(nil, listingErr, &firstSourceCalled),
				stubCandidateListFunc(nil, nil, &secondSourceCalled),
			},
			Matcher: &stubRootMatcher{},
		})

		target, err := handler.Handle(t.Context(), "my-feature")

		require.Error(t, err)
		assert.ErrorContains(t, err, "list candidates for source #1")
		assert.ErrorIs(t, err, listingErr)
		assert.Empty(t, target)
		assert.True(t, firstSourceCalled)
		assert.False(t, secondSourceCalled)
	})

	t.Run("should return matcher error when matching fails", func(t *testing.T) {
		matchErr := errors.New("match failed")
		handler := mustNewRootHandler(t, command.RootHandlerDeps{
			CandidateListers: []command.CandidateLister{stubCandidateListFunc([]zw.Candidate{{Display: "my-feature", Target: "/tmp/zw-my-feature"}}, nil, nil)},
			Matcher:          &stubRootMatcher{err: matchErr},
		})

		target, err := handler.Handle(t.Context(), "my-feature")

		require.Error(t, err)
		assert.ErrorIs(t, err, matchErr)
		assert.Empty(t, target)
	})

	t.Run("should return clear error when matcher returns no matches", func(t *testing.T) {
		handler := mustNewRootHandler(t, command.RootHandlerDeps{
			CandidateListers: []command.CandidateLister{stubCandidateListFunc([]zw.Candidate{{Display: "main", Target: "/tmp/zw-main"}}, nil, nil)},
			Matcher:          &stubRootMatcher{matches: nil},
		})

		target, err := handler.Handle(t.Context(), "feature")

		require.Error(t, err)
		assert.ErrorContains(t, err, `no worktree matches query "feature"`)
		assert.Empty(t, target)
	})

	t.Run("should return clear error when multiple matches share top score", func(t *testing.T) {
		handler := mustNewRootHandler(t, command.RootHandlerDeps{
			CandidateListers: []command.CandidateLister{stubCandidateListFunc([]zw.Candidate{{Display: "a", Target: "/tmp/a"}, {Display: "b", Target: "/tmp/b"}}, nil, nil)},
			Matcher: &stubRootMatcher{matches: []zw.Candidate{
				{Display: "a", Target: "/tmp/a", Score: 42},
				{Display: "b", Target: "/tmp/b", Score: 42},
			}},
		})

		target, err := handler.Handle(t.Context(), "a")

		require.Error(t, err)
		assert.ErrorContains(t, err, `multiple worktrees match query "a"`)
		assert.Empty(t, target)
	})

	t.Run("should return highest scored match when best score is unique", func(t *testing.T) {
		handler := mustNewRootHandler(t, command.RootHandlerDeps{
			CandidateListers: []command.CandidateLister{stubCandidateListFunc([]zw.Candidate{{Display: "main", Target: "/tmp/zw-main"}, {Display: "my-feature", Target: "/tmp/zw-my-feature"}}, nil, nil)},
			Matcher: &stubRootMatcher{matches: []zw.Candidate{
				{Display: "main", Target: "/tmp/zw-main", Score: 10},
				{Display: "my-feature", Target: "/tmp/zw-my-feature", Score: 20},
			}},
		})

		target, err := handler.Handle(t.Context(), "my")

		require.NoError(t, err)
		assert.Equal(t, "/tmp/zw-my-feature", target)
	})

	t.Run("should return branch target when top match is a branch candidate", func(t *testing.T) {
		handler := mustNewRootHandler(t, command.RootHandlerDeps{
			CandidateListers: []command.CandidateLister{stubCandidateListFunc([]zw.Candidate{{Type: zw.CandidateTypeLocalBranch, Display: "feature/login", Target: "feature/login"}}, nil, nil)},
			Matcher:          &stubRootMatcher{matches: []zw.Candidate{{Type: zw.CandidateTypeLocalBranch, Display: "feature/login", Target: "feature/login", Score: 50}}},
		})

		target, err := handler.Handle(t.Context(), "feature/login")

		require.NoError(t, err)
		assert.Equal(t, "feature/login", target)
	})

	t.Run("should normalize query input before passing it to matcher", func(t *testing.T) {
		matcher := &stubRootMatcher{matches: []zw.Candidate{{Target: "/tmp/zw-main", Score: 1}}}
		handler := mustNewRootHandler(t, command.RootHandlerDeps{
			CandidateListers: []command.CandidateLister{stubCandidateListFunc([]zw.Candidate{{Display: "main", Target: "/tmp/zw-main"}}, nil, nil)},
			Matcher:          matcher,
		})

		target, err := handler.Handle(t.Context(), "  main  ")

		require.NoError(t, err)
		assert.Equal(t, "/tmp/zw-main", target)
		assert.Equal(t, "main", matcher.receivedQuery)
	})

	t.Run("should merge candidates from candidate listers in priority order", func(t *testing.T) {
		matcher := &stubRootMatcher{matches: []zw.Candidate{{Target: "/Users/me/src/zw-main", Score: 1}}}
		handler := mustNewRootHandler(t, command.RootHandlerDeps{
			CandidateListers: []command.CandidateLister{
				stubCandidateListFunc([]zw.Candidate{{Type: zw.CandidateTypeWorktree, Display: "main", Target: "/Users/me/src/zw-main", CollisionKey: "main"}}, nil, nil),
				stubCandidateListFunc([]zw.Candidate{{Type: zw.CandidateTypeLocalBranch, Display: "feature/login", Target: "feature/login", CollisionKey: "feature/login"}}, nil, nil),
				stubCandidateListFunc([]zw.Candidate{{Type: zw.CandidateTypeRemoteBranch, Display: "origin/release/2026-02", Target: "origin/release/2026-02", CollisionKey: "release/2026-02"}}, nil, nil),
			},
			Matcher: matcher,
		})

		target, err := handler.Handle(t.Context(), "main")

		require.NoError(t, err)
		assert.Equal(t, "/Users/me/src/zw-main", target)
		assert.Equal(t, []zw.Candidate{
			{Type: zw.CandidateTypeWorktree, Display: "main", Target: "/Users/me/src/zw-main", CollisionKey: "main"},
			{Type: zw.CandidateTypeLocalBranch, Display: "feature/login", Target: "feature/login", CollisionKey: "feature/login"},
			{Type: zw.CandidateTypeRemoteBranch, Display: "origin/release/2026-02", Target: "origin/release/2026-02", CollisionKey: "release/2026-02"},
		}, matcher.receivedResults)
	})

	t.Run("should filter lower-priority collisions and prefer local over remote candidates", func(t *testing.T) {
		matcher := &stubRootMatcher{matches: []zw.Candidate{{Target: "/Users/me/src/zw-main", Score: 1}}}
		handler := mustNewRootHandler(t, command.RootHandlerDeps{
			CandidateListers: []command.CandidateLister{
				stubCandidateListFunc([]zw.Candidate{{Type: zw.CandidateTypeWorktree, Display: "main", Target: "/Users/me/src/zw-main", CollisionKey: "main"}}, nil, nil),
				stubCandidateListFunc([]zw.Candidate{
					{Type: zw.CandidateTypeLocalBranch, Display: "main", Target: "main", CollisionKey: "main"},
					{Type: zw.CandidateTypeLocalBranch, Display: "feature/login", Target: "feature/login", CollisionKey: "feature/login"},
				}, nil, nil),
				stubCandidateListFunc([]zw.Candidate{
					{Type: zw.CandidateTypeRemoteBranch, Display: "origin/main", Target: "origin/main", CollisionKey: "main"},
					{Type: zw.CandidateTypeRemoteBranch, Display: "origin/feature/login", Target: "origin/feature/login", CollisionKey: "feature/login"},
					{Type: zw.CandidateTypeRemoteBranch, Display: "origin/release/2026-02", Target: "origin/release/2026-02", CollisionKey: "release/2026-02"},
				}, nil, nil),
			},
			Matcher: matcher,
		})

		target, err := handler.Handle(t.Context(), "main")

		require.NoError(t, err)
		assert.Equal(t, "/Users/me/src/zw-main", target)
		assert.Equal(t, []zw.Candidate{
			{Type: zw.CandidateTypeWorktree, Display: "main", Target: "/Users/me/src/zw-main", CollisionKey: "main"},
			{Type: zw.CandidateTypeLocalBranch, Display: "feature/login", Target: "feature/login", CollisionKey: "feature/login"},
			{Type: zw.CandidateTypeRemoteBranch, Display: "origin/release/2026-02", Target: "origin/release/2026-02", CollisionKey: "release/2026-02"},
		}, matcher.receivedResults)
	})

	t.Run("should preserve same-priority candidates that share collision keys", func(t *testing.T) {
		matcher := &stubRootMatcher{matches: []zw.Candidate{{Target: "origin/main", Score: 1}}}
		handler := mustNewRootHandler(t, command.RootHandlerDeps{
			CandidateListers: []command.CandidateLister{
				stubCandidateListFunc(nil, nil, nil),
				stubCandidateListFunc(nil, nil, nil),
				stubCandidateListFunc([]zw.Candidate{
					{Type: zw.CandidateTypeRemoteBranch, Display: "origin/main", Target: "origin/main", CollisionKey: "main"},
					{Type: zw.CandidateTypeRemoteBranch, Display: "upstream/main", Target: "upstream/main", CollisionKey: "main"},
				}, nil, nil),
			},
			Matcher: matcher,
		})

		target, err := handler.Handle(t.Context(), "main")

		require.NoError(t, err)
		assert.Equal(t, "origin/main", target)
		assert.Equal(t, []zw.Candidate{
			{Type: zw.CandidateTypeRemoteBranch, Display: "origin/main", Target: "origin/main", CollisionKey: "main"},
			{Type: zw.CandidateTypeRemoteBranch, Display: "upstream/main", Target: "upstream/main", CollisionKey: "main"},
		}, matcher.receivedResults)
	})

	t.Run("should deduplicate candidates with identical type and target", func(t *testing.T) {
		matcher := &stubRootMatcher{matches: []zw.Candidate{{Target: "feature/login", Score: 1}}}
		handler := mustNewRootHandler(t, command.RootHandlerDeps{
			CandidateListers: []command.CandidateLister{
				stubCandidateListFunc([]zw.Candidate{{Type: zw.CandidateTypeLocalBranch, Display: "feature/login", Target: "feature/login", CollisionKey: "feature/login"}}, nil, nil),
				stubCandidateListFunc([]zw.Candidate{{Type: zw.CandidateTypeLocalBranch, Display: "feature/login", Target: "feature/login", CollisionKey: "feature/login"}}, nil, nil),
			},
			Matcher: matcher,
		})

		target, err := handler.Handle(t.Context(), "feature/login")

		require.NoError(t, err)
		assert.Equal(t, "feature/login", target)
		assert.Equal(t, []zw.Candidate{{Type: zw.CandidateTypeLocalBranch, Display: "feature/login", Target: "feature/login", CollisionKey: "feature/login"}}, matcher.receivedResults)
	})
}

func stubCandidateListFunc(candidates []zw.Candidate, listErr error, wasCalled *bool) command.CandidateLister {
	return func(_ context.Context) ([]zw.Candidate, error) {
		if wasCalled != nil {
			*wasCalled = true
		}

		if listErr != nil {
			return nil, listErr
		}

		return candidates, nil
	}
}

type stubRootMatcher struct {
	matches         []zw.Candidate
	err             error
	receivedQuery   string
	receivedResults []zw.Candidate
}

func (matcher *stubRootMatcher) Match(_ context.Context, candidates []zw.Candidate, query string) ([]zw.Candidate, error) {
	matcher.receivedQuery = query
	matcher.receivedResults = append([]zw.Candidate(nil), candidates...)

	if matcher.err != nil {
		return nil, matcher.err
	}

	return matcher.matches, nil
}

func mustNewRootHandler(t *testing.T, deps command.RootHandlerDeps) *command.RootHandler {
	t.Helper()

	handler, err := command.NewRootHandler(deps)
	require.NoError(t, err)

	return handler
}
