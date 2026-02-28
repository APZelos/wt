package command_test

import (
	"context"
	"errors"
	"testing"

	"github.com/apzelos/wt"
	"github.com/apzelos/wt/internal/command"
	"github.com/apzelos/wt/internal/prompt"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const defaultCreatedBranchWorktreePath = "/tmp/wt-created-branch-worktree"

func Test_NewRootHandler(t *testing.T) {
	t.Run("should return constructor error when candidate listers dependency is missing", func(t *testing.T) {
		handler, err := command.NewRootHandler(command.RootHandlerDeps{Matcher: &stubRootMatcher{}})

		require.Error(t, err)
		assert.ErrorIs(t, err, command.ErrRootCandidateListersRequired)
		assert.Nil(t, handler)
	})

	t.Run("should return constructor error when matcher dependency is missing", func(t *testing.T) {
		handler, err := command.NewRootHandler(command.RootHandlerDeps{
			CandidateListers: []command.CandidateLister{stubCandidateListFunc(nil, nil, nil)},
		})

		require.Error(t, err)
		assert.ErrorIs(t, err, command.ErrRootMatcherRequired)
		assert.Nil(t, handler)
	})

	t.Run("should return constructor error when prompter dependency is missing", func(t *testing.T) {
		handler, err := command.NewRootHandler(command.RootHandlerDeps{
			CandidateListers:        []command.CandidateLister{stubCandidateListFunc(nil, nil, nil)},
			Matcher:                 &stubRootMatcher{},
			WorktreeCreator:         &stubBranchWorktreeCreator{},
			WorktreeLayoutPersister: &stubWorktreeLayoutPersister{},
		})

		require.Error(t, err)
		assert.ErrorIs(t, err, command.ErrRootPrompterRequired)
		assert.Nil(t, handler)
	})

	t.Run("should return constructor error when branch worktree creator dependency is missing", func(t *testing.T) {
		handler, err := command.NewRootHandler(command.RootHandlerDeps{
			CandidateListers:        []command.CandidateLister{stubCandidateListFunc(nil, nil, nil)},
			Matcher:                 &stubRootMatcher{},
			Prompter:                &stubBranchPrompter{},
			WorktreeLayoutPersister: &stubWorktreeLayoutPersister{},
		})

		require.Error(t, err)
		assert.ErrorIs(t, err, command.ErrRootWorktreeCreatorRequired)
		assert.Nil(t, handler)
	})

	t.Run("should return constructor error when worktree layout persister dependency is missing", func(t *testing.T) {
		handler, err := command.NewRootHandler(command.RootHandlerDeps{
			CandidateListers: []command.CandidateLister{stubCandidateListFunc(nil, nil, nil)},
			Matcher:          &stubRootMatcher{},
			Prompter:         &stubBranchPrompter{},
			WorktreeCreator:  &stubBranchWorktreeCreator{},
		})

		require.Error(t, err)
		assert.ErrorIs(t, err, command.ErrRootLayoutPersisterRequired)
		assert.Nil(t, handler)
	})

	t.Run("should return constructor error when worktree layout is unsupported", func(t *testing.T) {
		handler, err := command.NewRootHandler(command.RootHandlerDeps{
			CandidateListers:        []command.CandidateLister{stubCandidateListFunc(nil, nil, nil)},
			Matcher:                 &stubRootMatcher{},
			Prompter:                &stubBranchPrompter{},
			WorktreeCreator:         &stubBranchWorktreeCreator{},
			WorktreeLayoutPersister: &stubWorktreeLayoutPersister{},
			WorktreeLayout:          wt.WorktreeLayout("unsupported"),
		})

		require.Error(t, err)
		assert.ErrorIs(t, err, command.ErrRootUnsupportedWorktreeLayout)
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
		assert.ErrorIs(t, err, command.ErrRootQueryRequired)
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
		assert.ErrorIs(t, err, command.ErrRootCandidateListerSource)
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
			CandidateListers: []command.CandidateLister{stubCandidateListFunc([]wt.Candidate{{Display: "my-feature", Target: "/tmp/wt-my-feature"}}, nil, nil)},
			Matcher:          &stubRootMatcher{err: matchErr},
		})

		target, err := handler.Handle(t.Context(), "my-feature")

		require.Error(t, err)
		assert.ErrorIs(t, err, matchErr)
		assert.Empty(t, target)
	})

	t.Run("should return clear error when matcher returns no matches", func(t *testing.T) {
		handler := mustNewRootHandler(t, command.RootHandlerDeps{
			CandidateListers: []command.CandidateLister{stubCandidateListFunc([]wt.Candidate{{Display: "main", Target: "/tmp/wt-main"}}, nil, nil)},
			Matcher:          &stubRootMatcher{matches: nil},
		})

		target, err := handler.Handle(t.Context(), "feature")

		require.Error(t, err)
		assert.ErrorIs(t, err, command.ErrRootNoWorktreeMatch)
		assert.ErrorContains(t, err, `no worktree matches query "feature"`)
		assert.Empty(t, target)
	})

	t.Run("should return clear error when multiple matches share top score", func(t *testing.T) {
		handler := mustNewRootHandler(t, command.RootHandlerDeps{
			CandidateListers: []command.CandidateLister{stubCandidateListFunc([]wt.Candidate{{Display: "a", Target: "/tmp/a"}, {Display: "b", Target: "/tmp/b"}}, nil, nil)},
			Matcher: &stubRootMatcher{matches: []wt.Candidate{
				{Display: "a", Target: "/tmp/a", Score: 42},
				{Display: "b", Target: "/tmp/b", Score: 42},
			}},
		})

		target, err := handler.Handle(t.Context(), "a")

		require.Error(t, err)
		assert.ErrorIs(t, err, command.ErrRootMultipleWorktreeMatches)
		assert.ErrorContains(t, err, `multiple worktrees match query "a"`)
		assert.Empty(t, target)
	})

	t.Run("should return highest scored worktree match when best score is unique", func(t *testing.T) {
		handler := mustNewRootHandler(t, command.RootHandlerDeps{
			CandidateListers: []command.CandidateLister{stubCandidateListFunc([]wt.Candidate{{Display: "main", Target: "/tmp/wt-main"}, {Display: "my-feature", Target: "/tmp/wt-my-feature"}}, nil, nil)},
			Matcher: &stubRootMatcher{matches: []wt.Candidate{
				{Type: wt.CandidateTypeWorktree, Display: "main", Target: "/tmp/wt-main", Score: 10},
				{Type: wt.CandidateTypeWorktree, Display: "my-feature", Target: "/tmp/wt-my-feature", Score: 20},
			}},
		})

		target, err := handler.Handle(t.Context(), "my")

		require.NoError(t, err)
		assert.Equal(t, "/tmp/wt-my-feature", target)
	})

	t.Run("should create worktree when top match is a local branch candidate", func(t *testing.T) {
		branchPrompter := &stubBranchPrompter{confirmResponse: true}
		branchCreator := &stubBranchWorktreeCreator{worktreePath: "/tmp/wt-feature-login"}
		layoutPersister := &stubWorktreeLayoutPersister{}

		handler := mustNewRootHandler(t, command.RootHandlerDeps{
			CandidateListers:        []command.CandidateLister{stubCandidateListFunc([]wt.Candidate{{Type: wt.CandidateTypeLocalBranch, Display: "feature/login", Target: "feature/login"}}, nil, nil)},
			Matcher:                 &stubRootMatcher{matches: []wt.Candidate{{Type: wt.CandidateTypeLocalBranch, Display: "feature/login", Target: "feature/login", Score: 50}}},
			Prompter:                branchPrompter,
			WorktreeCreator:         branchCreator,
			WorktreeLayoutPersister: layoutPersister,
			WorktreeLayout:          wt.WorktreeLayoutSibling,
		})

		target, err := handler.Handle(t.Context(), "feature/login")

		require.NoError(t, err)
		assert.Equal(t, "/tmp/wt-feature-login", target)
		assert.True(t, branchPrompter.confirmCalled)
		assert.Equal(t, prompt.ConfirmPrompt{Message: "Create worktree for feature/login?", DefaultYes: true}, branchPrompter.receivedConfirmPrompt)
		assert.False(t, branchPrompter.selectOneCalled)
		assert.True(t, branchCreator.called)
		assert.Equal(t, wt.WorktreeLayoutSibling, branchCreator.receivedLayout)
		assert.False(t, layoutPersister.called)
	})

	t.Run("should return error when branch worktree creation is declined", func(t *testing.T) {
		branchPrompter := &stubBranchPrompter{confirmResponse: false}
		branchCreator := &stubBranchWorktreeCreator{worktreePath: "/tmp/wt-feature-login"}

		handler := mustNewRootHandler(t, command.RootHandlerDeps{
			CandidateListers:        []command.CandidateLister{stubCandidateListFunc([]wt.Candidate{{Type: wt.CandidateTypeLocalBranch, Display: "feature/login", Target: "feature/login"}}, nil, nil)},
			Matcher:                 &stubRootMatcher{matches: []wt.Candidate{{Type: wt.CandidateTypeLocalBranch, Display: "feature/login", Target: "feature/login", Score: 50}}},
			Prompter:                branchPrompter,
			WorktreeCreator:         branchCreator,
			WorktreeLayoutPersister: &stubWorktreeLayoutPersister{},
		})

		target, err := handler.Handle(t.Context(), "feature/login")

		require.Error(t, err)
		assert.ErrorIs(t, err, command.ErrRootCreateWorktreeDeclined)
		assert.ErrorContains(t, err, `worktree creation declined for branch "feature/login"`)
		assert.Empty(t, target)
		assert.False(t, branchCreator.called)
	})

	t.Run("should return error when create-worktree confirmation fails", func(t *testing.T) {
		promptErr := errors.New("interactive prompt failed")
		branchPrompter := &stubBranchPrompter{confirmErr: promptErr}

		handler := mustNewRootHandler(t, command.RootHandlerDeps{
			CandidateListers:        []command.CandidateLister{stubCandidateListFunc([]wt.Candidate{{Type: wt.CandidateTypeRemoteBranch, Display: "origin/feature/login", Target: "origin/feature/login", CollisionKey: "feature/login"}}, nil, nil)},
			Matcher:                 &stubRootMatcher{matches: []wt.Candidate{{Type: wt.CandidateTypeRemoteBranch, Display: "origin/feature/login", Target: "origin/feature/login", CollisionKey: "feature/login", Score: 60}}},
			Prompter:                branchPrompter,
			WorktreeCreator:         &stubBranchWorktreeCreator{worktreePath: "/tmp/wt-feature-login"},
			WorktreeLayoutPersister: &stubWorktreeLayoutPersister{},
		})

		target, err := handler.Handle(t.Context(), "feature/login")

		require.Error(t, err)
		assert.ErrorContains(t, err, `confirm worktree creation for branch "origin/feature/login"`)
		assert.ErrorIs(t, err, promptErr)
		assert.Empty(t, target)
		assert.Equal(t, prompt.ConfirmPrompt{Message: "Create worktree for origin/feature/login?", DefaultYes: true}, branchPrompter.receivedConfirmPrompt)
	})

	t.Run("should prompt for layout and persist it when layout is unresolved", func(t *testing.T) {
		branchPrompter := &stubBranchPrompter{confirmResponse: true, selectedValue: string(wt.WorktreeLayoutSubdir)}
		branchCreator := &stubBranchWorktreeCreator{worktreePath: "/tmp/wt-feature-login"}
		layoutPersister := &stubWorktreeLayoutPersister{}

		handler := mustNewRootHandler(t, command.RootHandlerDeps{
			CandidateListers:        []command.CandidateLister{stubCandidateListFunc([]wt.Candidate{{Type: wt.CandidateTypeLocalBranch, Display: "feature/login", Target: "feature/login"}}, nil, nil)},
			Matcher:                 &stubRootMatcher{matches: []wt.Candidate{{Type: wt.CandidateTypeLocalBranch, Display: "feature/login", Target: "feature/login", Score: 50}}},
			Prompter:                branchPrompter,
			WorktreeCreator:         branchCreator,
			WorktreeLayoutPersister: layoutPersister,
		})

		target, err := handler.Handle(t.Context(), "feature/login")

		require.NoError(t, err)
		assert.Equal(t, "/tmp/wt-feature-login", target)
		assert.True(t, branchPrompter.selectOneCalled)
		assert.Equal(t, prompt.SelectOnePrompt{
			Title: "Choose layout:",
			Options: []prompt.SelectOneOption{
				{Value: "sibling", Label: "sibling"},
				{Value: "subdir", Label: "subdir"},
			},
		}, branchPrompter.receivedSelectOnePrompt)
		assert.True(t, layoutPersister.called)
		assert.Equal(t, wt.WorktreeLayoutSubdir, layoutPersister.persistedLayout)
		assert.Equal(t, wt.WorktreeLayoutSubdir, branchCreator.receivedLayout)
	})

	t.Run("should return error when selecting layout fails", func(t *testing.T) {
		selectOneErr := errors.New("layout prompt failed")
		branchPrompter := &stubBranchPrompter{confirmResponse: true, selectOneErr: selectOneErr}

		handler := mustNewRootHandler(t, command.RootHandlerDeps{
			CandidateListers:        []command.CandidateLister{stubCandidateListFunc([]wt.Candidate{{Type: wt.CandidateTypeLocalBranch, Display: "feature/login", Target: "feature/login"}}, nil, nil)},
			Matcher:                 &stubRootMatcher{matches: []wt.Candidate{{Type: wt.CandidateTypeLocalBranch, Display: "feature/login", Target: "feature/login", Score: 50}}},
			Prompter:                branchPrompter,
			WorktreeCreator:         &stubBranchWorktreeCreator{worktreePath: "/tmp/wt-feature-login"},
			WorktreeLayoutPersister: &stubWorktreeLayoutPersister{},
		})

		target, err := handler.Handle(t.Context(), "feature/login")

		require.Error(t, err)
		assert.ErrorContains(t, err, "select worktree layout")
		assert.ErrorIs(t, err, selectOneErr)
		assert.Empty(t, target)
	})

	t.Run("should return error when selected layout is empty", func(t *testing.T) {
		branchPrompter := &stubBranchPrompter{confirmResponse: true, selectedValue: ""}

		handler := mustNewRootHandler(t, command.RootHandlerDeps{
			CandidateListers:        []command.CandidateLister{stubCandidateListFunc([]wt.Candidate{{Type: wt.CandidateTypeLocalBranch, Display: "feature/login", Target: "feature/login"}}, nil, nil)},
			Matcher:                 &stubRootMatcher{matches: []wt.Candidate{{Type: wt.CandidateTypeLocalBranch, Display: "feature/login", Target: "feature/login", Score: 50}}},
			Prompter:                branchPrompter,
			WorktreeCreator:         &stubBranchWorktreeCreator{worktreePath: "/tmp/wt-feature-login"},
			WorktreeLayoutPersister: &stubWorktreeLayoutPersister{},
		})

		target, err := handler.Handle(t.Context(), "feature/login")

		require.Error(t, err)
		assert.ErrorIs(t, err, command.ErrRootSelectedLayoutRequired)
		assert.Empty(t, target)
	})

	t.Run("should return error when selected layout is unsupported", func(t *testing.T) {
		branchPrompter := &stubBranchPrompter{confirmResponse: true, selectedValue: "unsupported"}

		handler := mustNewRootHandler(t, command.RootHandlerDeps{
			CandidateListers:        []command.CandidateLister{stubCandidateListFunc([]wt.Candidate{{Type: wt.CandidateTypeLocalBranch, Display: "feature/login", Target: "feature/login"}}, nil, nil)},
			Matcher:                 &stubRootMatcher{matches: []wt.Candidate{{Type: wt.CandidateTypeLocalBranch, Display: "feature/login", Target: "feature/login", Score: 50}}},
			Prompter:                branchPrompter,
			WorktreeCreator:         &stubBranchWorktreeCreator{worktreePath: "/tmp/wt-feature-login"},
			WorktreeLayoutPersister: &stubWorktreeLayoutPersister{},
		})

		target, err := handler.Handle(t.Context(), "feature/login")

		require.Error(t, err)
		assert.ErrorIs(t, err, command.ErrRootUnsupportedWorktreeLayout)
		assert.Empty(t, target)
	})

	t.Run("should return error when persisting selected layout fails", func(t *testing.T) {
		persistErr := errors.New("cannot write local config")
		layoutPersister := &stubWorktreeLayoutPersister{err: persistErr}

		handler := mustNewRootHandler(t, command.RootHandlerDeps{
			CandidateListers:        []command.CandidateLister{stubCandidateListFunc([]wt.Candidate{{Type: wt.CandidateTypeLocalBranch, Display: "feature/login", Target: "feature/login"}}, nil, nil)},
			Matcher:                 &stubRootMatcher{matches: []wt.Candidate{{Type: wt.CandidateTypeLocalBranch, Display: "feature/login", Target: "feature/login", Score: 50}}},
			Prompter:                &stubBranchPrompter{confirmResponse: true, selectedValue: string(wt.WorktreeLayoutSibling)},
			WorktreeCreator:         &stubBranchWorktreeCreator{worktreePath: "/tmp/wt-feature-login"},
			WorktreeLayoutPersister: layoutPersister,
		})

		target, err := handler.Handle(t.Context(), "feature/login")

		require.Error(t, err)
		assert.ErrorContains(t, err, "persist local worktree layout")
		assert.ErrorIs(t, err, persistErr)
		assert.Empty(t, target)
	})

	t.Run("should return error when creating branch worktree fails", func(t *testing.T) {
		createErr := errors.New("git worktree add failed")

		handler := mustNewRootHandler(t, command.RootHandlerDeps{
			CandidateListers:        []command.CandidateLister{stubCandidateListFunc([]wt.Candidate{{Type: wt.CandidateTypeRemoteBranch, Display: "origin/feature/login", Target: "origin/feature/login", CollisionKey: "feature/login"}}, nil, nil)},
			Matcher:                 &stubRootMatcher{matches: []wt.Candidate{{Type: wt.CandidateTypeRemoteBranch, Display: "origin/feature/login", Target: "origin/feature/login", CollisionKey: "feature/login", Score: 90}}},
			Prompter:                &stubBranchPrompter{confirmResponse: true},
			WorktreeCreator:         &stubBranchWorktreeCreator{err: createErr},
			WorktreeLayoutPersister: &stubWorktreeLayoutPersister{},
			WorktreeLayout:          wt.WorktreeLayoutSibling,
		})

		target, err := handler.Handle(t.Context(), "feature/login")

		require.Error(t, err)
		assert.ErrorContains(t, err, `create worktree for branch "origin/feature/login"`)
		assert.ErrorIs(t, err, createErr)
		assert.Empty(t, target)
	})

	t.Run("should return clear error when top match has unsupported candidate type", func(t *testing.T) {
		handler := mustNewRootHandler(t, command.RootHandlerDeps{
			CandidateListers: []command.CandidateLister{stubCandidateListFunc([]wt.Candidate{{Type: wt.CandidateType("unsupported"), Target: "value"}}, nil, nil)},
			Matcher:          &stubRootMatcher{matches: []wt.Candidate{{Type: wt.CandidateType("unsupported"), Target: "value", Score: 1}}},
		})

		target, err := handler.Handle(t.Context(), "value")

		require.Error(t, err)
		assert.ErrorIs(t, err, command.ErrRootUnsupportedCandidateType)
		assert.Empty(t, target)
	})

	t.Run("should normalize query input before passing it to matcher", func(t *testing.T) {
		matcher := &stubRootMatcher{matches: []wt.Candidate{{Type: wt.CandidateTypeWorktree, Target: "/tmp/wt-main", Score: 1}}}
		handler := mustNewRootHandler(t, command.RootHandlerDeps{
			CandidateListers: []command.CandidateLister{stubCandidateListFunc([]wt.Candidate{{Display: "main", Target: "/tmp/wt-main"}}, nil, nil)},
			Matcher:          matcher,
		})

		target, err := handler.Handle(t.Context(), "  main  ")

		require.NoError(t, err)
		assert.Equal(t, "/tmp/wt-main", target)
		assert.Equal(t, "main", matcher.receivedQuery)
	})

	t.Run("should merge candidates from candidate listers in priority order", func(t *testing.T) {
		matcher := &stubRootMatcher{matches: []wt.Candidate{{Type: wt.CandidateTypeWorktree, Target: "/Users/me/src/wt-main", Score: 1}}}
		handler := mustNewRootHandler(t, command.RootHandlerDeps{
			CandidateListers: []command.CandidateLister{
				stubCandidateListFunc([]wt.Candidate{{Type: wt.CandidateTypeWorktree, Display: "main", Target: "/Users/me/src/wt-main", CollisionKey: "main"}}, nil, nil),
				stubCandidateListFunc([]wt.Candidate{{Type: wt.CandidateTypeLocalBranch, Display: "feature/login", Target: "feature/login", CollisionKey: "feature/login"}}, nil, nil),
				stubCandidateListFunc([]wt.Candidate{{Type: wt.CandidateTypeRemoteBranch, Display: "origin/release/2026-02", Target: "origin/release/2026-02", CollisionKey: "release/2026-02"}}, nil, nil),
			},
			Matcher: matcher,
		})

		target, err := handler.Handle(t.Context(), "main")

		require.NoError(t, err)
		assert.Equal(t, "/Users/me/src/wt-main", target)
		assert.Equal(t, []wt.Candidate{
			{Type: wt.CandidateTypeWorktree, Display: "main", Target: "/Users/me/src/wt-main", CollisionKey: "main"},
			{Type: wt.CandidateTypeLocalBranch, Display: "feature/login", Target: "feature/login", CollisionKey: "feature/login"},
			{Type: wt.CandidateTypeRemoteBranch, Display: "origin/release/2026-02", Target: "origin/release/2026-02", CollisionKey: "release/2026-02"},
		}, matcher.receivedResults)
	})

	t.Run("should filter lower-priority collisions and prefer local over remote candidates", func(t *testing.T) {
		matcher := &stubRootMatcher{matches: []wt.Candidate{{Type: wt.CandidateTypeWorktree, Target: "/Users/me/src/wt-main", Score: 1}}}
		handler := mustNewRootHandler(t, command.RootHandlerDeps{
			CandidateListers: []command.CandidateLister{
				stubCandidateListFunc([]wt.Candidate{{Type: wt.CandidateTypeWorktree, Display: "main", Target: "/Users/me/src/wt-main", CollisionKey: "main"}}, nil, nil),
				stubCandidateListFunc([]wt.Candidate{
					{Type: wt.CandidateTypeLocalBranch, Display: "main", Target: "main", CollisionKey: "main"},
					{Type: wt.CandidateTypeLocalBranch, Display: "feature/login", Target: "feature/login", CollisionKey: "feature/login"},
				}, nil, nil),
				stubCandidateListFunc([]wt.Candidate{
					{Type: wt.CandidateTypeRemoteBranch, Display: "origin/main", Target: "origin/main", CollisionKey: "main"},
					{Type: wt.CandidateTypeRemoteBranch, Display: "origin/feature/login", Target: "origin/feature/login", CollisionKey: "feature/login"},
					{Type: wt.CandidateTypeRemoteBranch, Display: "origin/release/2026-02", Target: "origin/release/2026-02", CollisionKey: "release/2026-02"},
				}, nil, nil),
			},
			Matcher: matcher,
		})

		target, err := handler.Handle(t.Context(), "main")

		require.NoError(t, err)
		assert.Equal(t, "/Users/me/src/wt-main", target)
		assert.Equal(t, []wt.Candidate{
			{Type: wt.CandidateTypeWorktree, Display: "main", Target: "/Users/me/src/wt-main", CollisionKey: "main"},
			{Type: wt.CandidateTypeLocalBranch, Display: "feature/login", Target: "feature/login", CollisionKey: "feature/login"},
			{Type: wt.CandidateTypeRemoteBranch, Display: "origin/release/2026-02", Target: "origin/release/2026-02", CollisionKey: "release/2026-02"},
		}, matcher.receivedResults)
	})

	t.Run("should preserve same-priority candidates that share collision keys", func(t *testing.T) {
		matcher := &stubRootMatcher{matches: []wt.Candidate{{Type: wt.CandidateTypeRemoteBranch, Target: "origin/main", CollisionKey: "main", Score: 1}}}
		handler := mustNewRootHandler(t, command.RootHandlerDeps{
			CandidateListers: []command.CandidateLister{
				stubCandidateListFunc(nil, nil, nil),
				stubCandidateListFunc(nil, nil, nil),
				stubCandidateListFunc([]wt.Candidate{
					{Type: wt.CandidateTypeRemoteBranch, Display: "origin/main", Target: "origin/main", CollisionKey: "main"},
					{Type: wt.CandidateTypeRemoteBranch, Display: "upstream/main", Target: "upstream/main", CollisionKey: "main"},
				}, nil, nil),
			},
			Matcher: matcher,
		})

		target, err := handler.Handle(t.Context(), "main")

		require.NoError(t, err)
		assert.Equal(t, defaultCreatedBranchWorktreePath, target)
		assert.Equal(t, []wt.Candidate{
			{Type: wt.CandidateTypeRemoteBranch, Display: "origin/main", Target: "origin/main", CollisionKey: "main"},
			{Type: wt.CandidateTypeRemoteBranch, Display: "upstream/main", Target: "upstream/main", CollisionKey: "main"},
		}, matcher.receivedResults)
	})

	t.Run("should deduplicate candidates with identical type and target", func(t *testing.T) {
		matcher := &stubRootMatcher{matches: []wt.Candidate{{Type: wt.CandidateTypeLocalBranch, Target: "feature/login", CollisionKey: "feature/login", Score: 1}}}
		handler := mustNewRootHandler(t, command.RootHandlerDeps{
			CandidateListers: []command.CandidateLister{
				stubCandidateListFunc([]wt.Candidate{{Type: wt.CandidateTypeLocalBranch, Display: "feature/login", Target: "feature/login", CollisionKey: "feature/login"}}, nil, nil),
				stubCandidateListFunc([]wt.Candidate{{Type: wt.CandidateTypeLocalBranch, Display: "feature/login", Target: "feature/login", CollisionKey: "feature/login"}}, nil, nil),
			},
			Matcher: matcher,
		})

		target, err := handler.Handle(t.Context(), "feature/login")

		require.NoError(t, err)
		assert.Equal(t, defaultCreatedBranchWorktreePath, target)
		assert.Equal(t, []wt.Candidate{{Type: wt.CandidateTypeLocalBranch, Display: "feature/login", Target: "feature/login", CollisionKey: "feature/login"}}, matcher.receivedResults)
	})
}

func stubCandidateListFunc(candidates []wt.Candidate, listErr error, wasCalled *bool) command.CandidateLister {
	return func(_ context.Context) ([]wt.Candidate, error) {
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
	matches         []wt.Candidate
	err             error
	receivedQuery   string
	receivedResults []wt.Candidate
}

func (matcher *stubRootMatcher) Match(_ context.Context, candidates []wt.Candidate, query string) ([]wt.Candidate, error) {
	matcher.receivedQuery = query
	matcher.receivedResults = append([]wt.Candidate(nil), candidates...)

	if matcher.err != nil {
		return nil, matcher.err
	}

	return matcher.matches, nil
}

type stubBranchPrompter struct {
	confirmResponse bool
	confirmErr      error
	selectedValue   string
	selectOneErr    error

	confirmCalled           bool
	selectOneCalled         bool
	receivedConfirmPrompt   prompt.ConfirmPrompt
	receivedSelectOnePrompt prompt.SelectOnePrompt
}

func (prompter *stubBranchPrompter) Confirm(_ context.Context, promptInput prompt.ConfirmPrompt) (bool, error) {
	prompter.confirmCalled = true
	prompter.receivedConfirmPrompt = promptInput

	if prompter.confirmErr != nil {
		return false, prompter.confirmErr
	}

	return prompter.confirmResponse, nil
}

func (prompter *stubBranchPrompter) SelectOne(_ context.Context, promptInput prompt.SelectOnePrompt) (string, error) {
	prompter.selectOneCalled = true
	prompter.receivedSelectOnePrompt = promptInput

	if prompter.selectOneErr != nil {
		return "", prompter.selectOneErr
	}

	return prompter.selectedValue, nil
}

type stubBranchWorktreeCreator struct {
	worktreePath      string
	err               error
	called            bool
	receivedCandidate wt.Candidate
	receivedLayout    wt.WorktreeLayout
}

func (creator *stubBranchWorktreeCreator) CreateWorktreeForBranchCandidate(_ context.Context, candidate wt.Candidate, layout wt.WorktreeLayout) (string, error) {
	creator.called = true
	creator.receivedCandidate = candidate
	creator.receivedLayout = layout

	if creator.err != nil {
		return "", creator.err
	}

	return creator.worktreePath, nil
}

type stubWorktreeLayoutPersister struct {
	err             error
	called          bool
	persistedLayout wt.WorktreeLayout
}

func (persister *stubWorktreeLayoutPersister) PersistLocalWorktreeLayout(layout wt.WorktreeLayout) error {
	persister.called = true
	persister.persistedLayout = layout

	if persister.err != nil {
		return persister.err
	}

	return nil
}

func mustNewRootHandler(t *testing.T, deps command.RootHandlerDeps) *command.RootHandler {
	t.Helper()

	if deps.Prompter == nil {
		deps.Prompter = &stubBranchPrompter{
			confirmResponse: true,
			selectedValue:   string(wt.WorktreeLayoutSibling),
		}
	}

	if deps.WorktreeCreator == nil {
		deps.WorktreeCreator = &stubBranchWorktreeCreator{worktreePath: defaultCreatedBranchWorktreePath}
	}

	if deps.WorktreeLayoutPersister == nil {
		deps.WorktreeLayoutPersister = &stubWorktreeLayoutPersister{}
	}

	handler, err := command.NewRootHandler(deps)
	require.NoError(t, err)

	return handler
}
