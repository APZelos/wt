package command_test

import (
	"context"
	"errors"
	"testing"

	"github.com/apzelos/zw"
	"github.com/apzelos/zw/internal/command"
	"github.com/apzelos/zw/internal/logger"
	"github.com/apzelos/zw/internal/match"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_RootHandler(t *testing.T) {
	t.Run("should return constructor error when worktree lister dependency is missing", func(t *testing.T) {
		handler, err := command.NewRootHandler(command.RootHandlerDeps{Matcher: &stubMatcher{}})

		require.Error(t, err)
		assert.ErrorContains(t, err, "worktree lister is required")
		assert.Nil(t, handler)
	})

	t.Run("should return constructor error when matcher dependency is missing", func(t *testing.T) {
		handler, err := command.NewRootHandler(command.RootHandlerDeps{WorktreeLister: &stubWorktreeLister{}})

		require.Error(t, err)
		assert.ErrorContains(t, err, "matcher is required")
		assert.Nil(t, handler)
	})

	t.Run("should return error when normalized query is empty", func(t *testing.T) {
		handler := mustNewRootHandler(t, command.RootHandlerDeps{
			WorktreeLister: &stubWorktreeLister{},
			Matcher:        &stubMatcher{},
		})

		target, err := handler.Handle(t.Context(), "   ")

		require.Error(t, err)
		assert.ErrorContains(t, err, "query cannot be empty")
		assert.Empty(t, target)
	})

	t.Run("should return listing error when worktree listing fails", func(t *testing.T) {
		listingErr := errors.New("failed to list worktrees")
		handler := mustNewRootHandler(t, command.RootHandlerDeps{
			WorktreeLister: &stubWorktreeLister{err: listingErr},
			Matcher:        &stubMatcher{},
		})

		target, err := handler.Handle(t.Context(), "my-feature")

		require.Error(t, err)
		assert.ErrorIs(t, err, listingErr)
		assert.Empty(t, target)
	})

	t.Run("should return matcher error when exact matching fails", func(t *testing.T) {
		matchErr := errors.New("failed to match query")
		handler := mustNewRootHandler(t, command.RootHandlerDeps{
			WorktreeLister: &stubWorktreeLister{
				candidates: []zw.Candidate{{Display: "my-feature", Target: "/Users/me/src/zw-my-feature"}},
			},
			Matcher: &stubMatcher{err: matchErr},
		})

		target, err := handler.Handle(t.Context(), "my-feature")

		require.Error(t, err)
		assert.ErrorIs(t, err, matchErr)
		assert.Empty(t, target)
	})

	t.Run("should return clear error when exact match is not found", func(t *testing.T) {
		handler := mustNewRootHandler(t, command.RootHandlerDeps{
			WorktreeLister: &stubWorktreeLister{
				candidates: []zw.Candidate{{
					Display: "main",
					Target:  "/Users/me/src/zw-main",
					Terms: []zw.MatchTerm{
						{Value: "main", Source: zw.MatchTermSourceBranch},
					},
				}},
			},
			Matcher: mustNewExactMatcher(t),
		})

		target, err := handler.Handle(t.Context(), "my-feature")

		require.Error(t, err)
		assert.ErrorContains(t, err, `no worktree matches query "my-feature"`)
		assert.Empty(t, target)
	})

	t.Run("should return clear error when multiple exact matches are found", func(t *testing.T) {
		handler := mustNewRootHandler(t, command.RootHandlerDeps{
			WorktreeLister: &stubWorktreeLister{
				candidates: []zw.Candidate{
					{
						Display: "my-feature",
						Target:  "/Users/me/src/zw-my-feature-a",
						Terms:   []zw.MatchTerm{{Value: "my-feature", Source: zw.MatchTermSourceBranch}},
					},
					{
						Display: "my-feature",
						Target:  "/Users/me/src/zw-my-feature-b",
						Terms:   []zw.MatchTerm{{Value: "my-feature", Source: zw.MatchTermSourceBranch}},
					},
				},
			},
			Matcher: mustNewExactMatcher(t),
		})

		target, err := handler.Handle(t.Context(), "my-feature")

		require.Error(t, err)
		assert.ErrorContains(t, err, `multiple worktrees match query "my-feature"`)
		assert.Empty(t, target)
	})

	t.Run("should return highest scored match when multiple matches have a unique best score", func(t *testing.T) {
		handler := mustNewRootHandler(t, command.RootHandlerDeps{
			WorktreeLister: &stubWorktreeLister{},
			Matcher: &stubMatcher{matches: []zw.Candidate{
				{Display: "my-feature", Target: "/Users/me/src/zw-my-feature", Score: 35},
				{Display: "my-feature-v2", Target: "/Users/me/src/zw-my-feature-v2", Score: 21},
			}},
		})

		target, err := handler.Handle(t.Context(), "myf")

		require.NoError(t, err)
		assert.Equal(t, "/Users/me/src/zw-my-feature", target)
	})

	t.Run("should return clear error when multiple matches share the highest score", func(t *testing.T) {
		handler := mustNewRootHandler(t, command.RootHandlerDeps{
			WorktreeLister: &stubWorktreeLister{},
			Matcher: &stubMatcher{matches: []zw.Candidate{
				{Display: "my-feature-a", Target: "/Users/me/src/zw-my-feature-a", Score: 42},
				{Display: "my-feature-b", Target: "/Users/me/src/zw-my-feature-b", Score: 42},
				{Display: "my-feature-c", Target: "/Users/me/src/zw-my-feature-c", Score: 7},
			}},
		})

		target, err := handler.Handle(t.Context(), "myf")

		require.Error(t, err)
		assert.ErrorContains(t, err, `multiple worktrees match query "myf"`)
		assert.Empty(t, target)
	})

	t.Run("should return matched worktree path when exact match is found after query normalization", func(t *testing.T) {
		handler := mustNewRootHandler(t, command.RootHandlerDeps{
			WorktreeLister: &stubWorktreeLister{
				candidates: []zw.Candidate{
					{
						Display: "main",
						Target:  "/Users/me/src/zw-main",
						Terms: []zw.MatchTerm{
							{Value: "main", Source: zw.MatchTermSourceBranch},
							{Value: "zw-main", Source: zw.MatchTermSourceDirectory},
						},
					},
					{
						Display: "My-Feature",
						Target:  "/Users/me/src/zw-my-feature",
						Terms: []zw.MatchTerm{
							{Value: "My-Feature", Source: zw.MatchTermSourceBranch},
							{Value: "zw-my-feature", Source: zw.MatchTermSourceDirectory},
						},
					},
				},
			},
			Matcher: mustNewExactMatcher(t),
		})

		target, err := handler.Handle(t.Context(), "  my-feature  ")

		require.NoError(t, err)
		assert.Equal(t, "/Users/me/src/zw-my-feature", target)
	})

	t.Run("should return matched worktree path when exact misses and fuzzy fallback finds one match", func(t *testing.T) {
		hybridMatcher := mustNewHybridMatcher(t)

		handler := mustNewRootHandler(t, command.RootHandlerDeps{
			WorktreeLister: &stubWorktreeLister{
				candidates: []zw.Candidate{
					{
						Display: "main",
						Target:  "/Users/me/src/zw-main",
						Terms: []zw.MatchTerm{
							{Value: "main", Source: zw.MatchTermSourceBranch},
							{Value: "zw-main", Source: zw.MatchTermSourceDirectory},
						},
					},
					{
						Display: "my-feature",
						Target:  "/Users/me/src/zw-my-feature",
						Terms: []zw.MatchTerm{
							{Value: "my-feature", Source: zw.MatchTermSourceBranch},
							{Value: "zw-my-feature", Source: zw.MatchTermSourceDirectory},
						},
					},
				},
			},
			Matcher: hybridMatcher,
		})

		target, err := handler.Handle(t.Context(), "myf")

		require.NoError(t, err)
		assert.Equal(t, "/Users/me/src/zw-my-feature", target)
	})

	t.Run("should keep exact path selection when exact returns one match and fuzzy could also match", func(t *testing.T) {
		hybridMatcher := mustNewHybridMatcher(t)

		handler := mustNewRootHandler(t, command.RootHandlerDeps{
			WorktreeLister: &stubWorktreeLister{
				candidates: []zw.Candidate{
					{
						Display: "main",
						Target:  "/Users/me/src/zw-main",
						Terms: []zw.MatchTerm{
							{Value: "main", Source: zw.MatchTermSourceBranch},
							{Value: "zw-main", Source: zw.MatchTermSourceDirectory},
						},
					},
					{
						Display: "maintain",
						Target:  "/Users/me/src/zw-maintain",
						Terms: []zw.MatchTerm{
							{Value: "maintain", Source: zw.MatchTermSourceBranch},
							{Value: "zw-maintain", Source: zw.MatchTermSourceDirectory},
						},
					},
				},
			},
			Matcher: hybridMatcher,
		})

		target, err := handler.Handle(t.Context(), "main")

		require.NoError(t, err)
		assert.Equal(t, "/Users/me/src/zw-main", target)
	})
}

type stubWorktreeLister struct {
	candidates []zw.Candidate
	err        error
}

func (stub *stubWorktreeLister) ListWorktrees(_ context.Context) ([]zw.Candidate, error) {
	if stub.err != nil {
		return nil, stub.err
	}

	return stub.candidates, nil
}

type stubMatcher struct {
	matches []zw.Candidate
	err     error
}

func (stub *stubMatcher) Match(_ context.Context, _ []zw.Candidate, _ string) ([]zw.Candidate, error) {
	if stub.err != nil {
		return nil, stub.err
	}

	return stub.matches, nil
}

func mustNewRootHandler(t *testing.T, deps command.RootHandlerDeps) *command.RootHandler {
	t.Helper()

	handler, err := command.NewRootHandler(deps)
	require.NoError(t, err)

	return handler
}

func mustNewHybridMatcher(t *testing.T) *match.HybridMatcher {
	t.Helper()

	exactMatcher := mustNewExactMatcher(t)
	fuzzyMatcher := mustNewFuzzyMatcher(t)

	hybridMatcher, err := match.NewHybridMatcher(match.HybridMatcherDeps{
		Matchers: []match.Matcher{exactMatcher, fuzzyMatcher},
		Logger:   logger.NewNoop(),
	})
	require.NoError(t, err)

	return hybridMatcher
}

func mustNewExactMatcher(t *testing.T) *match.ExactMatcher {
	t.Helper()

	exactMatcher, err := match.NewExactMatcher(match.ExactMatcherDeps{Logger: logger.NewNoop()})
	require.NoError(t, err)

	return exactMatcher
}

func mustNewFuzzyMatcher(t *testing.T) *match.FuzzyMatcher {
	t.Helper()

	fuzzyMatcher, err := match.NewFuzzyMatcher(match.FuzzyMatcherDeps{Logger: logger.NewNoop()})
	require.NoError(t, err)

	return fuzzyMatcher
}
