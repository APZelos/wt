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

const defaultCreatedNewBranchWorktreePath = "/tmp/wt-created-new-branch-worktree"

func Test_NewRootCreateHandler(t *testing.T) {
	t.Run("should return constructor error when candidate listers dependency is missing", func(t *testing.T) {
		handler, err := command.NewRootCreateHandler(command.RootCreateHandlerDeps{ExactMatcher: &stubRootMatcher{}})

		require.Error(t, err)
		assert.ErrorIs(t, err, command.ErrRootCandidateListersRequired)
		assert.Nil(t, handler)
	})

	t.Run("should return constructor error when exact matcher dependency is missing", func(t *testing.T) {
		handler, err := command.NewRootCreateHandler(command.RootCreateHandlerDeps{
			CandidateListers: []command.CandidateLister{stubCandidateListFunc(nil, nil, nil)},
		})

		require.Error(t, err)
		assert.ErrorIs(t, err, command.ErrRootCreateMatcherRequired)
		assert.Nil(t, handler)
	})

	t.Run("should return constructor error when create prompter dependency is missing", func(t *testing.T) {
		handler, err := command.NewRootCreateHandler(command.RootCreateHandlerDeps{
			CandidateListers:        []command.CandidateLister{stubCandidateListFunc(nil, nil, nil)},
			ExactMatcher:            &stubRootMatcher{},
			WorktreeCreator:         &stubRootCreateWorktreeCreator{},
			WorktreeLayoutPersister: &stubWorktreeLayoutPersister{},
		})

		require.Error(t, err)
		assert.ErrorIs(t, err, command.ErrRootCreatePrompterRequired)
		assert.Nil(t, handler)
	})

	t.Run("should return constructor error when create worktree creator dependency is missing", func(t *testing.T) {
		handler, err := command.NewRootCreateHandler(command.RootCreateHandlerDeps{
			CandidateListers:        []command.CandidateLister{stubCandidateListFunc(nil, nil, nil)},
			ExactMatcher:            &stubRootMatcher{},
			Prompter:                &stubRootCreatePrompter{},
			WorktreeLayoutPersister: &stubWorktreeLayoutPersister{},
		})

		require.Error(t, err)
		assert.ErrorIs(t, err, command.ErrRootCreateWorktreeCreatorRequired)
		assert.Nil(t, handler)
	})

	t.Run("should return constructor error when worktree layout persister dependency is missing", func(t *testing.T) {
		handler, err := command.NewRootCreateHandler(command.RootCreateHandlerDeps{
			CandidateListers: []command.CandidateLister{stubCandidateListFunc(nil, nil, nil)},
			ExactMatcher:     &stubRootMatcher{},
			Prompter:         &stubRootCreatePrompter{},
			WorktreeCreator:  &stubRootCreateWorktreeCreator{},
		})

		require.Error(t, err)
		assert.ErrorIs(t, err, command.ErrRootCreateLayoutPersisterRequired)
		assert.Nil(t, handler)
	})

	t.Run("should return constructor error when worktree layout is unsupported", func(t *testing.T) {
		handler, err := command.NewRootCreateHandler(command.RootCreateHandlerDeps{
			CandidateListers:        []command.CandidateLister{stubCandidateListFunc(nil, nil, nil)},
			ExactMatcher:            &stubRootMatcher{},
			Prompter:                &stubRootCreatePrompter{},
			WorktreeCreator:         &stubRootCreateWorktreeCreator{},
			WorktreeLayoutPersister: &stubWorktreeLayoutPersister{},
			WorktreeLayout:          wt.WorktreeLayout("unsupported"),
		})

		require.Error(t, err)
		assert.ErrorIs(t, err, command.ErrRootUnsupportedWorktreeLayout)
		assert.Nil(t, handler)
	})
}

func Test_RootCreateHandler_Handle(t *testing.T) {
	t.Run("should return error when normalized query is empty", func(t *testing.T) {
		handler := mustNewRootCreateHandler(t, command.RootCreateHandlerDeps{
			CandidateListers: []command.CandidateLister{stubCandidateListFunc(nil, nil, nil)},
			ExactMatcher:     &stubRootMatcher{},
		})

		target, err := handler.Handle(t.Context(), "   ")

		require.Error(t, err)
		assert.ErrorIs(t, err, command.ErrRootQueryRequired)
		assert.Empty(t, target)
	})

	t.Run("should return existing worktree path for exact worktree match", func(t *testing.T) {
		createPrompter := &stubRootCreatePrompter{}
		worktreeCreator := &stubRootCreateWorktreeCreator{currentBranch: "main"}

		handler := mustNewRootCreateHandler(t, command.RootCreateHandlerDeps{
			CandidateListers: []command.CandidateLister{stubCandidateListFunc([]wt.Candidate{{Type: wt.CandidateTypeWorktree, Target: "/tmp/wt-main"}}, nil, nil)},
			ExactMatcher:     &stubRootMatcher{matches: []wt.Candidate{{Type: wt.CandidateTypeWorktree, Target: "/tmp/wt-main", Score: 1}}},
			Prompter:         createPrompter,
			WorktreeCreator:  worktreeCreator,
		})

		target, err := handler.Handle(t.Context(), "main")

		require.NoError(t, err)
		assert.Equal(t, "/tmp/wt-main", target)
		assert.Empty(t, createPrompter.receivedTextInputPrompts)
		assert.False(t, createPrompter.selectOneCalled)
		assert.False(t, worktreeCreator.currentBranchCalled)
		assert.False(t, worktreeCreator.createCalled)
	})

	t.Run("should return explicit error for exact local branch match", func(t *testing.T) {
		handler := mustNewRootCreateHandler(t, command.RootCreateHandlerDeps{
			CandidateListers: []command.CandidateLister{stubCandidateListFunc([]wt.Candidate{{Type: wt.CandidateTypeLocalBranch, Display: "feature/login", Target: "feature/login"}}, nil, nil)},
			ExactMatcher: &stubRootMatcher{matches: []wt.Candidate{
				{Type: wt.CandidateTypeLocalBranch, Display: "feature/login", Target: "feature/login", Score: 1},
			}},
		})

		target, err := handler.Handle(t.Context(), "feature/login")

		require.Error(t, err)
		assert.ErrorIs(t, err, command.ErrRootCreateModeExactBranchExists)
		assert.ErrorContains(t, err, `exact branch candidate already exists in create mode "feature/login"`)
		assert.Empty(t, target)
	})

	t.Run("should return explicit error for exact remote branch match", func(t *testing.T) {
		handler := mustNewRootCreateHandler(t, command.RootCreateHandlerDeps{
			CandidateListers: []command.CandidateLister{stubCandidateListFunc([]wt.Candidate{{Type: wt.CandidateTypeRemoteBranch, Display: "origin/feature/login", Target: "origin/feature/login", CollisionKey: "feature/login"}}, nil, nil)},
			ExactMatcher: &stubRootMatcher{matches: []wt.Candidate{
				{Type: wt.CandidateTypeRemoteBranch, Display: "origin/feature/login", Target: "origin/feature/login", CollisionKey: "feature/login", Score: 1},
			}},
		})

		target, err := handler.Handle(t.Context(), "feature/login")

		require.Error(t, err)
		assert.ErrorIs(t, err, command.ErrRootCreateModeExactBranchExists)
		assert.ErrorContains(t, err, `exact branch candidate already exists in create mode "origin/feature/login"`)
		assert.Empty(t, target)
	})

	t.Run("should return clear error when multiple exact matches share top score", func(t *testing.T) {
		handler := mustNewRootCreateHandler(t, command.RootCreateHandlerDeps{
			CandidateListers: []command.CandidateLister{stubCandidateListFunc([]wt.Candidate{{Type: wt.CandidateTypeWorktree, Target: "/tmp/a"}, {Type: wt.CandidateTypeWorktree, Target: "/tmp/b"}}, nil, nil)},
			ExactMatcher: &stubRootMatcher{matches: []wt.Candidate{
				{Type: wt.CandidateTypeWorktree, Target: "/tmp/a", Score: 1},
				{Type: wt.CandidateTypeWorktree, Target: "/tmp/b", Score: 1},
			}},
		})

		target, err := handler.Handle(t.Context(), "feature")

		require.Error(t, err)
		assert.ErrorIs(t, err, command.ErrRootMultipleWorktreeMatches)
		assert.Empty(t, target)
	})

	t.Run("should prompt for create inputs and create worktree when no exact match exists", func(t *testing.T) {
		createPrompter := &stubRootCreatePrompter{textInputResponses: []string{" feature/login ", " origin/main "}}
		worktreeCreator := &stubRootCreateWorktreeCreator{currentBranch: "main", createPath: "/tmp/wt-feature-login"}

		handler := mustNewRootCreateHandler(t, command.RootCreateHandlerDeps{
			CandidateListers: []command.CandidateLister{stubCandidateListFunc([]wt.Candidate{{Type: wt.CandidateTypeWorktree, Target: "/tmp/wt-main"}}, nil, nil)},
			ExactMatcher:     &stubRootMatcher{matches: nil},
			Prompter:         createPrompter,
			WorktreeCreator:  worktreeCreator,
			WorktreeLayout:   wt.WorktreeLayoutSibling,
		})

		target, err := handler.Handle(t.Context(), "feature/login")

		require.NoError(t, err)
		assert.Equal(t, "/tmp/wt-feature-login", target)
		require.Len(t, createPrompter.receivedTextInputPrompts, 2)
		assert.Equal(t, prompt.TextInputPrompt{Message: "Worktree name", DefaultValue: "feature/login", Required: true}, createPrompter.receivedTextInputPrompts[0])
		assert.Equal(t, prompt.TextInputPrompt{Message: "Base branch", DefaultValue: "main", Required: true}, createPrompter.receivedTextInputPrompts[1])
		assert.True(t, worktreeCreator.currentBranchCalled)
		assert.True(t, worktreeCreator.createCalled)
		assert.Equal(t, "feature/login", worktreeCreator.receivedWorktreeName)
		assert.Equal(t, "origin/main", worktreeCreator.receivedBaseBranch)
		assert.Equal(t, wt.WorktreeLayoutSibling, worktreeCreator.receivedLayout)
	})

	t.Run("should propagate prompt cancellation when worktree name prompt is canceled", func(t *testing.T) {
		createPrompter := &stubRootCreatePrompter{textInputErrors: []error{context.Canceled}}

		handler := mustNewRootCreateHandler(t, command.RootCreateHandlerDeps{
			CandidateListers: []command.CandidateLister{stubCandidateListFunc(nil, nil, nil)},
			ExactMatcher:     &stubRootMatcher{matches: nil},
			Prompter:         createPrompter,
			WorktreeCreator:  &stubRootCreateWorktreeCreator{currentBranch: "main", createPath: "/tmp/wt-feature-login"},
			WorktreeLayout:   wt.WorktreeLayoutSibling,
		})

		target, err := handler.Handle(t.Context(), "feature/login")

		require.Error(t, err)
		assert.ErrorContains(t, err, "prompt worktree name")
		assert.ErrorIs(t, err, context.Canceled)
		assert.Empty(t, target)
	})

	t.Run("should return error when current branch resolution fails", func(t *testing.T) {
		resolveErr := errors.New("detached head")
		worktreeCreator := &stubRootCreateWorktreeCreator{currentBranchErr: resolveErr}

		handler := mustNewRootCreateHandler(t, command.RootCreateHandlerDeps{
			CandidateListers: []command.CandidateLister{stubCandidateListFunc(nil, nil, nil)},
			ExactMatcher:     &stubRootMatcher{matches: nil},
			Prompter:         &stubRootCreatePrompter{textInputResponses: []string{"feature/login", "main"}},
			WorktreeCreator:  worktreeCreator,
			WorktreeLayout:   wt.WorktreeLayoutSibling,
		})

		target, err := handler.Handle(t.Context(), "feature/login")

		require.Error(t, err)
		assert.ErrorContains(t, err, "resolve current branch")
		assert.ErrorIs(t, err, resolveErr)
		assert.Empty(t, target)
		assert.True(t, worktreeCreator.currentBranchCalled)
		assert.False(t, worktreeCreator.createCalled)
	})

	t.Run("should return error when current branch is empty", func(t *testing.T) {
		handler := mustNewRootCreateHandler(t, command.RootCreateHandlerDeps{
			CandidateListers: []command.CandidateLister{stubCandidateListFunc(nil, nil, nil)},
			ExactMatcher:     &stubRootMatcher{matches: nil},
			Prompter:         &stubRootCreatePrompter{textInputResponses: []string{"feature/login", "main"}},
			WorktreeCreator:  &stubRootCreateWorktreeCreator{currentBranch: "   "},
			WorktreeLayout:   wt.WorktreeLayoutSibling,
		})

		target, err := handler.Handle(t.Context(), "feature/login")

		require.Error(t, err)
		assert.ErrorIs(t, err, command.ErrRootCreateModeCurrentBranchRequired)
		assert.Empty(t, target)
	})

	t.Run("should prompt for layout and persist it when layout is unresolved", func(t *testing.T) {
		createPrompter := &stubRootCreatePrompter{
			textInputResponses: []string{"feature/login", "main"},
			selectedValue:      string(wt.WorktreeLayoutSubdir),
		}
		layoutPersister := &stubWorktreeLayoutPersister{}
		worktreeCreator := &stubRootCreateWorktreeCreator{currentBranch: "main", createPath: "/tmp/wt-feature-login"}

		handler := mustNewRootCreateHandler(t, command.RootCreateHandlerDeps{
			CandidateListers:        []command.CandidateLister{stubCandidateListFunc(nil, nil, nil)},
			ExactMatcher:            &stubRootMatcher{matches: nil},
			Prompter:                createPrompter,
			WorktreeCreator:         worktreeCreator,
			WorktreeLayoutPersister: layoutPersister,
		})

		target, err := handler.Handle(t.Context(), "feature/login")

		require.NoError(t, err)
		assert.Equal(t, "/tmp/wt-feature-login", target)
		assert.True(t, createPrompter.selectOneCalled)
		assert.Equal(t, prompt.SelectOnePrompt{
			Title: "Choose layout:",
			Options: []prompt.SelectOneOption{
				{Value: "sibling", Label: "sibling"},
				{Value: "subdir", Label: "subdir"},
			},
		}, createPrompter.receivedSelectOnePrompt)
		assert.True(t, layoutPersister.called)
		assert.Equal(t, wt.WorktreeLayoutSubdir, layoutPersister.persistedLayout)
		assert.Equal(t, wt.WorktreeLayoutSubdir, worktreeCreator.receivedLayout)
	})

	t.Run("should use configured layout without showing layout prompt", func(t *testing.T) {
		createPrompter := &stubRootCreatePrompter{textInputResponses: []string{"feature/login", "main"}}
		layoutPersister := &stubWorktreeLayoutPersister{}

		handler := mustNewRootCreateHandler(t, command.RootCreateHandlerDeps{
			CandidateListers:        []command.CandidateLister{stubCandidateListFunc(nil, nil, nil)},
			ExactMatcher:            &stubRootMatcher{matches: nil},
			Prompter:                createPrompter,
			WorktreeCreator:         &stubRootCreateWorktreeCreator{currentBranch: "main", createPath: "/tmp/wt-feature-login"},
			WorktreeLayoutPersister: layoutPersister,
			WorktreeLayout:          wt.WorktreeLayoutSibling,
		})

		target, err := handler.Handle(t.Context(), "feature/login")

		require.NoError(t, err)
		assert.Equal(t, "/tmp/wt-feature-login", target)
		assert.False(t, createPrompter.selectOneCalled)
		assert.False(t, layoutPersister.called)
	})

	t.Run("should return error when prompted worktree name is empty", func(t *testing.T) {
		createPrompter := &stubRootCreatePrompter{textInputResponses: []string{"   "}}

		handler := mustNewRootCreateHandler(t, command.RootCreateHandlerDeps{
			CandidateListers: []command.CandidateLister{stubCandidateListFunc(nil, nil, nil)},
			ExactMatcher:     &stubRootMatcher{matches: nil},
			Prompter:         createPrompter,
			WorktreeCreator:  &stubRootCreateWorktreeCreator{currentBranch: "main", createPath: "/tmp/wt-feature-login"},
			WorktreeLayout:   wt.WorktreeLayoutSibling,
		})

		target, err := handler.Handle(t.Context(), "feature/login")

		require.Error(t, err)
		assert.ErrorIs(t, err, command.ErrRootCreateModeWorktreeNameRequired)
		assert.Empty(t, target)
	})

	t.Run("should return error when prompted base branch is empty", func(t *testing.T) {
		createPrompter := &stubRootCreatePrompter{textInputResponses: []string{"feature/login", "   "}}

		handler := mustNewRootCreateHandler(t, command.RootCreateHandlerDeps{
			CandidateListers: []command.CandidateLister{stubCandidateListFunc(nil, nil, nil)},
			ExactMatcher:     &stubRootMatcher{matches: nil},
			Prompter:         createPrompter,
			WorktreeCreator:  &stubRootCreateWorktreeCreator{currentBranch: "main", createPath: "/tmp/wt-feature-login"},
			WorktreeLayout:   wt.WorktreeLayoutSibling,
		})

		target, err := handler.Handle(t.Context(), "feature/login")

		require.Error(t, err)
		assert.ErrorIs(t, err, command.ErrRootCreateModeBaseBranchRequired)
		assert.Empty(t, target)
	})

	t.Run("should return error when creating new-branch worktree fails", func(t *testing.T) {
		createErr := errors.New("git worktree add failed")

		handler := mustNewRootCreateHandler(t, command.RootCreateHandlerDeps{
			CandidateListers: []command.CandidateLister{stubCandidateListFunc(nil, nil, nil)},
			ExactMatcher:     &stubRootMatcher{matches: nil},
			Prompter:         &stubRootCreatePrompter{textInputResponses: []string{"feature/login", "main"}},
			WorktreeCreator:  &stubRootCreateWorktreeCreator{currentBranch: "main", createErr: createErr},
			WorktreeLayout:   wt.WorktreeLayoutSibling,
		})

		target, err := handler.Handle(t.Context(), "feature/login")

		require.Error(t, err)
		assert.ErrorContains(t, err, `create worktree for new branch "feature/login" from base "main"`)
		assert.ErrorIs(t, err, createErr)
		assert.Empty(t, target)
	})
}

type stubRootCreatePrompter struct {
	textInputResponses []string
	textInputErrors    []error
	selectedValue      string
	selectOneErr       error

	receivedTextInputPrompts []prompt.TextInputPrompt
	receivedSelectOnePrompt  prompt.SelectOnePrompt
	selectOneCalled          bool
	textInputCallCount       int
}

func (prompter *stubRootCreatePrompter) TextInput(_ context.Context, promptInput prompt.TextInputPrompt) (string, error) {
	prompter.receivedTextInputPrompts = append(prompter.receivedTextInputPrompts, promptInput)

	callIndex := prompter.textInputCallCount
	prompter.textInputCallCount++

	if callIndex < len(prompter.textInputErrors) && prompter.textInputErrors[callIndex] != nil {
		return "", prompter.textInputErrors[callIndex]
	}

	if callIndex < len(prompter.textInputResponses) {
		return prompter.textInputResponses[callIndex], nil
	}

	return "", nil
}

func (prompter *stubRootCreatePrompter) SelectOne(_ context.Context, promptInput prompt.SelectOnePrompt) (string, error) {
	prompter.selectOneCalled = true
	prompter.receivedSelectOnePrompt = promptInput

	if prompter.selectOneErr != nil {
		return "", prompter.selectOneErr
	}

	return prompter.selectedValue, nil
}

type stubRootCreateWorktreeCreator struct {
	currentBranch    string
	currentBranchErr error
	createPath       string
	createErr        error

	currentBranchCalled  bool
	createCalled         bool
	receivedWorktreeName string
	receivedBaseBranch   string
	receivedLayout       wt.WorktreeLayout
}

func (creator *stubRootCreateWorktreeCreator) CurrentBranch(_ context.Context) (string, error) {
	creator.currentBranchCalled = true

	if creator.currentBranchErr != nil {
		return "", creator.currentBranchErr
	}

	return creator.currentBranch, nil
}

func (creator *stubRootCreateWorktreeCreator) CreateWorktreeForNewBranch(_ context.Context, worktreeName string, baseBranch string, layout wt.WorktreeLayout) (string, error) {
	creator.createCalled = true
	creator.receivedWorktreeName = worktreeName
	creator.receivedBaseBranch = baseBranch
	creator.receivedLayout = layout

	if creator.createErr != nil {
		return "", creator.createErr
	}

	return creator.createPath, nil
}

func mustNewRootCreateHandler(t *testing.T, deps command.RootCreateHandlerDeps) *command.RootCreateHandler {
	t.Helper()

	if deps.ExactMatcher == nil {
		deps.ExactMatcher = &stubRootMatcher{}
	}

	if deps.Prompter == nil {
		deps.Prompter = &stubRootCreatePrompter{textInputResponses: []string{"feature/login", "main"}, selectedValue: string(wt.WorktreeLayoutSibling)}
	}

	if deps.WorktreeCreator == nil {
		deps.WorktreeCreator = &stubRootCreateWorktreeCreator{currentBranch: "main", createPath: defaultCreatedNewBranchWorktreePath}
	}

	if deps.WorktreeLayoutPersister == nil {
		deps.WorktreeLayoutPersister = &stubWorktreeLayoutPersister{}
	}

	handler, err := command.NewRootCreateHandler(deps)
	require.NoError(t, err)

	return handler
}
