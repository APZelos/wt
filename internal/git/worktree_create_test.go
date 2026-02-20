package git_test

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/apzelos/zw"
	"github.com/apzelos/zw/internal/git"
	"github.com/apzelos/zw/internal/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func Test_CreateWorktreeForBranchCandidate(t *testing.T) {
	t.Run("should create local branch worktree in sibling layout anchored to primary worktree", func(t *testing.T) {
		runner := new(MockRunner)
		workspaceDirectory := filepath.Join(string(filepath.Separator), "Users", "me", "console")
		currentWorktreeRoot := filepath.Join(workspaceDirectory, "review")
		expectedWorktreePath := filepath.Join(workspaceDirectory, "feature", "login")

		expectPrimaryWorktreeRootResolution(runner, currentWorktreeRoot, filepath.Join("..", "main", ".git"))
		runner.On("Run", mock.Anything, []string{"worktree", "add", expectedWorktreePath, "feature/login"}).Return("", "", nil).Once()

		gitClient := mustNewGitClient(t, runner)

		worktreePath, err := gitClient.CreateWorktreeForBranchCandidate(t.Context(), zw.Candidate{
			Type:   zw.CandidateTypeLocalBranch,
			Target: "feature/login",
		}, zw.WorktreeLayoutSibling)

		require.NoError(t, err)
		assert.Equal(t, expectedWorktreePath, worktreePath)
		runner.AssertExpectations(t)
	})

	t.Run("should create local branch worktree in subdir layout under primary worktree", func(t *testing.T) {
		runner := new(MockRunner)
		primaryWorktreeRoot := filepath.Join(string(filepath.Separator), "Users", "me", "console", "main")
		expectedWorktreePath := filepath.Join(primaryWorktreeRoot, ".worktrees", "release", "2026-02")

		expectPrimaryWorktreeRootResolution(runner, primaryWorktreeRoot, ".git")
		runner.On("Run", mock.Anything, []string{"worktree", "add", expectedWorktreePath, "release/2026-02"}).Return("", "", nil).Once()

		gitClient := mustNewGitClient(t, runner)

		worktreePath, err := gitClient.CreateWorktreeForBranchCandidate(t.Context(), zw.Candidate{
			Type:   zw.CandidateTypeLocalBranch,
			Target: "release/2026-02",
		}, zw.WorktreeLayoutSubdir)

		require.NoError(t, err)
		assert.Equal(t, expectedWorktreePath, worktreePath)
		runner.AssertExpectations(t)
	})

	t.Run("should create remote branch worktree with tracking branch arguments", func(t *testing.T) {
		runner := new(MockRunner)
		workspaceDirectory := filepath.Join(string(filepath.Separator), "Users", "me", "console")
		currentWorktreeRoot := filepath.Join(workspaceDirectory, "review")
		expectedWorktreePath := filepath.Join(workspaceDirectory, "feature", "login")

		expectPrimaryWorktreeRootResolution(runner, currentWorktreeRoot, filepath.Join("..", "main", ".git"))
		runner.On("Run", mock.Anything, []string{"worktree", "add", "--track", "-b", "feature/login", expectedWorktreePath, "origin/feature/login"}).Return("", "", nil).Once()

		gitClient := mustNewGitClient(t, runner)

		worktreePath, err := gitClient.CreateWorktreeForBranchCandidate(t.Context(), zw.Candidate{
			Type:         zw.CandidateTypeRemoteBranch,
			Target:       "origin/feature/login",
			CollisionKey: "feature/login",
		}, zw.WorktreeLayoutSibling)

		require.NoError(t, err)
		assert.Equal(t, expectedWorktreePath, worktreePath)
		runner.AssertExpectations(t)
	})

	t.Run("should return error when remote branch collision key is missing", func(t *testing.T) {
		runner := new(MockRunner)
		gitClient := mustNewGitClient(t, runner)

		worktreePath, err := gitClient.CreateWorktreeForBranchCandidate(t.Context(), zw.Candidate{
			Type:   zw.CandidateTypeRemoteBranch,
			Target: "origin/release/2026-02",
		}, zw.WorktreeLayoutSibling)

		require.Error(t, err)
		assert.ErrorContains(t, err, "remote branch collision key is required")
		assert.Empty(t, worktreePath)
	})

	t.Run("should return command error when worktree add fails", func(t *testing.T) {
		runner := new(MockRunner)
		workspaceDirectory := filepath.Join(string(filepath.Separator), "Users", "me", "console")
		primaryWorktreeRoot := filepath.Join(workspaceDirectory, "main")
		expectedWorktreePath := filepath.Join(workspaceDirectory, "feature", "login")
		commandErr := errors.New("git worktree add failed")

		expectPrimaryWorktreeRootResolution(runner, primaryWorktreeRoot, ".git")
		runner.On("Run", mock.Anything, []string{"worktree", "add", expectedWorktreePath, "feature/login"}).Return("", "", commandErr).Once()

		gitClient := mustNewGitClient(t, runner)

		worktreePath, err := gitClient.CreateWorktreeForBranchCandidate(t.Context(), zw.Candidate{
			Type:   zw.CandidateTypeLocalBranch,
			Target: "feature/login",
		}, zw.WorktreeLayoutSibling)

		require.Error(t, err)
		assert.ErrorContains(t, err, "git worktree add")
		assert.ErrorIs(t, err, commandErr)
		assert.Empty(t, worktreePath)
		runner.AssertExpectations(t)
	})

	t.Run("should return error when current worktree root cannot be resolved", func(t *testing.T) {
		runner := new(MockRunner)
		resolveErr := errors.New("git rev-parse failed")
		runner.On("Run", mock.Anything, []string{"-C", ".", "rev-parse", "--show-toplevel"}).Return("", "", resolveErr).Once()

		gitClient := mustNewGitClient(t, runner)

		worktreePath, err := gitClient.CreateWorktreeForBranchCandidate(t.Context(), zw.Candidate{
			Type:   zw.CandidateTypeLocalBranch,
			Target: "feature/login",
		}, zw.WorktreeLayoutSibling)

		require.Error(t, err)
		assert.ErrorContains(t, err, "resolve current worktree root")
		assert.ErrorIs(t, err, resolveErr)
		assert.Empty(t, worktreePath)
		runner.AssertExpectations(t)
	})

	t.Run("should return error when common git directory cannot be resolved", func(t *testing.T) {
		runner := new(MockRunner)
		currentWorktreeRoot := filepath.Join(string(filepath.Separator), "Users", "me", "console", "main")
		resolveErr := errors.New("git common dir resolution failed")

		runner.On("Run", mock.Anything, []string{"-C", ".", "rev-parse", "--show-toplevel"}).Return(currentWorktreeRoot+"\n", "", nil).Once()
		runner.On("Run", mock.Anything, []string{"-C", currentWorktreeRoot, "rev-parse", "--git-common-dir"}).Return("", "", resolveErr).Once()

		gitClient := mustNewGitClient(t, runner)

		worktreePath, err := gitClient.CreateWorktreeForBranchCandidate(t.Context(), zw.Candidate{
			Type:   zw.CandidateTypeLocalBranch,
			Target: "feature/login",
		}, zw.WorktreeLayoutSibling)

		require.Error(t, err)
		assert.ErrorContains(t, err, "resolve primary worktree root")
		assert.ErrorIs(t, err, resolveErr)
		assert.Empty(t, worktreePath)
		runner.AssertExpectations(t)
	})

	t.Run("should return error when common git directory output is malformed", func(t *testing.T) {
		runner := new(MockRunner)
		currentWorktreeRoot := filepath.Join(string(filepath.Separator), "Users", "me", "console", "main")

		runner.On("Run", mock.Anything, []string{"-C", ".", "rev-parse", "--show-toplevel"}).Return(currentWorktreeRoot+"\n", "", nil).Once()
		runner.On("Run", mock.Anything, []string{"-C", currentWorktreeRoot, "rev-parse", "--git-common-dir"}).Return("objects\n", "", nil).Once()

		gitClient := mustNewGitClient(t, runner)

		worktreePath, err := gitClient.CreateWorktreeForBranchCandidate(t.Context(), zw.Candidate{
			Type:   zw.CandidateTypeLocalBranch,
			Target: "feature/login",
		}, zw.WorktreeLayoutSibling)

		require.Error(t, err)
		assert.ErrorContains(t, err, "does not end with")
		assert.Empty(t, worktreePath)
		runner.AssertExpectations(t)
	})

	t.Run("should return error when layout is unsupported", func(t *testing.T) {
		runner := new(MockRunner)
		gitClient := mustNewGitClient(t, runner)

		worktreePath, err := gitClient.CreateWorktreeForBranchCandidate(t.Context(), zw.Candidate{
			Type:   zw.CandidateTypeLocalBranch,
			Target: "feature/login",
		}, zw.WorktreeLayout("unknown"))

		require.Error(t, err)
		assert.ErrorContains(t, err, "unsupported worktree layout")
		assert.Empty(t, worktreePath)
	})

	t.Run("should return error when branch candidate type is unsupported", func(t *testing.T) {
		runner := new(MockRunner)
		gitClient := mustNewGitClient(t, runner)

		worktreePath, err := gitClient.CreateWorktreeForBranchCandidate(t.Context(), zw.Candidate{
			Type:   zw.CandidateTypeWorktree,
			Target: filepath.Join(string(filepath.Separator), "Users", "me", "console", "main"),
		}, zw.WorktreeLayoutSibling)

		require.Error(t, err)
		assert.ErrorContains(t, err, "unsupported branch candidate type")
		assert.Empty(t, worktreePath)
	})

	t.Run("should return error when remote candidate target is empty", func(t *testing.T) {
		runner := new(MockRunner)
		gitClient := mustNewGitClient(t, runner)

		worktreePath, err := gitClient.CreateWorktreeForBranchCandidate(t.Context(), zw.Candidate{
			Type:         zw.CandidateTypeRemoteBranch,
			Target:       "",
			CollisionKey: "feature/login",
		}, zw.WorktreeLayoutSibling)

		require.Error(t, err)
		assert.ErrorContains(t, err, "remote branch target is required")
		assert.Empty(t, worktreePath)
	})
}

func mustNewGitClient(t *testing.T, runner *MockRunner) *git.Client {
	t.Helper()

	gitClient, err := git.New(git.Deps{Runner: runner, Logger: logger.NewNoop()})
	require.NoError(t, err)

	return gitClient
}

func expectPrimaryWorktreeRootResolution(runner *MockRunner, currentWorktreeRoot string, commonGitDirectory string) {
	runner.On("Run", mock.Anything, []string{"-C", ".", "rev-parse", "--show-toplevel"}).Return(currentWorktreeRoot+"\n", "", nil).Once()
	runner.On("Run", mock.Anything, []string{"-C", currentWorktreeRoot, "rev-parse", "--git-common-dir"}).Return(commonGitDirectory+"\n", "", nil).Once()
}
