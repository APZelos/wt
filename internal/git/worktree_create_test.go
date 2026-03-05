package git_test

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/apzelos/wt"
	"github.com/apzelos/wt/internal/git"
	"github.com/apzelos/wt/internal/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func Test_CreateWorktreeForBranchCandidate(t *testing.T) {
	t.Run("should create local branch worktree in sibling layout anchored to primary worktree", func(t *testing.T) {
		runner := new(MockRunner)
		workspaceDirectory := filepath.Join(string(filepath.Separator), "Users", "me", "console")
		currentWorktreeRoot := filepath.Join(workspaceDirectory, "review")
		expectedWorktreePath := filepath.Join(workspaceDirectory, "main-feature", "login")

		expectPrimaryWorktreeRootResolution(runner, currentWorktreeRoot, filepath.Join("..", "main", ".git"))
		runner.On("Run", mock.Anything, []string{"worktree", "add", expectedWorktreePath, "feature/login"}).Return("", "", nil).Once()

		gitClient := mustNewGitClient(t, runner)

		worktreePath, err := gitClient.CreateWorktreeForBranchCandidate(t.Context(), wt.Candidate{
			Type:   wt.CandidateTypeLocalBranch,
			Target: "feature/login",
		}, wt.WorktreeLayoutSibling)

		require.NoError(t, err)
		assert.Equal(t, expectedWorktreePath, worktreePath)
		runner.AssertExpectations(t)
	})

	t.Run("should flatten sibling worktree path when slugify is enabled", func(t *testing.T) {
		runner := new(MockRunner)
		workspaceDirectory := filepath.Join(string(filepath.Separator), "Users", "me", "console")
		currentWorktreeRoot := filepath.Join(workspaceDirectory, "review")
		expectedWorktreePath := filepath.Join(workspaceDirectory, "main-feature-login")

		expectPrimaryWorktreeRootResolution(runner, currentWorktreeRoot, filepath.Join("..", "main", ".git"))
		runner.On("Run", mock.Anything, []string{"worktree", "add", expectedWorktreePath, "feature/login"}).Return("", "", nil).Once()

		gitClient := mustNewGitClientWithOptions(t, runner, git.Options{Slugify: true})

		worktreePath, err := gitClient.CreateWorktreeForBranchCandidate(t.Context(), wt.Candidate{
			Type:   wt.CandidateTypeLocalBranch,
			Target: "feature/login",
		}, wt.WorktreeLayoutSibling)

		require.NoError(t, err)
		assert.Equal(t, expectedWorktreePath, worktreePath)
		runner.AssertExpectations(t)
	})

	t.Run("should use default sibling format when sibling format option is empty", func(t *testing.T) {
		runner := new(MockRunner)
		workspaceDirectory := filepath.Join(string(filepath.Separator), "Users", "me", "console")
		currentWorktreeRoot := filepath.Join(workspaceDirectory, "review")
		expectedWorktreePath := filepath.Join(workspaceDirectory, "main-release", "2026-02")

		expectPrimaryWorktreeRootResolution(runner, currentWorktreeRoot, filepath.Join("..", "main", ".git"))
		runner.On("Run", mock.Anything, []string{"worktree", "add", expectedWorktreePath, "release/2026-02"}).Return("", "", nil).Once()

		gitClient := mustNewGitClientWithOptions(t, runner, git.Options{SiblingFormat: "   "})

		worktreePath, err := gitClient.CreateWorktreeForBranchCandidate(t.Context(), wt.Candidate{
			Type:   wt.CandidateTypeLocalBranch,
			Target: "release/2026-02",
		}, wt.WorktreeLayoutSibling)

		require.NoError(t, err)
		assert.Equal(t, expectedWorktreePath, worktreePath)
		runner.AssertExpectations(t)
	})

	t.Run("should apply custom sibling format when creating sibling worktree", func(t *testing.T) {
		runner := new(MockRunner)
		workspaceDirectory := filepath.Join(string(filepath.Separator), "Users", "me", "console")
		currentWorktreeRoot := filepath.Join(workspaceDirectory, "review")
		expectedWorktreePath := filepath.Join(workspaceDirectory, "wt-feature", "login-from-main")

		expectPrimaryWorktreeRootResolution(runner, currentWorktreeRoot, filepath.Join("..", "main", ".git"))
		runner.On("Run", mock.Anything, []string{"worktree", "add", expectedWorktreePath, "feature/login"}).Return("", "", nil).Once()

		gitClient := mustNewGitClientWithOptions(t, runner, git.Options{SiblingFormat: "wt-${WORKTREE}-from-${REPO}"})

		worktreePath, err := gitClient.CreateWorktreeForBranchCandidate(t.Context(), wt.Candidate{
			Type:   wt.CandidateTypeLocalBranch,
			Target: "feature/login",
		}, wt.WorktreeLayoutSibling)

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

		worktreePath, err := gitClient.CreateWorktreeForBranchCandidate(t.Context(), wt.Candidate{
			Type:   wt.CandidateTypeLocalBranch,
			Target: "release/2026-02",
		}, wt.WorktreeLayoutSubdir)

		require.NoError(t, err)
		assert.Equal(t, expectedWorktreePath, worktreePath)
		runner.AssertExpectations(t)
	})

	t.Run("should flatten subdir worktree path when slugify is enabled", func(t *testing.T) {
		runner := new(MockRunner)
		primaryWorktreeRoot := filepath.Join(string(filepath.Separator), "Users", "me", "console", "main")
		expectedWorktreePath := filepath.Join(primaryWorktreeRoot, ".worktrees", "release-2026-02")

		expectPrimaryWorktreeRootResolution(runner, primaryWorktreeRoot, ".git")
		runner.On("Run", mock.Anything, []string{"worktree", "add", expectedWorktreePath, "release/2026-02"}).Return("", "", nil).Once()

		gitClient := mustNewGitClientWithOptions(t, runner, git.Options{Slugify: true})

		worktreePath, err := gitClient.CreateWorktreeForBranchCandidate(t.Context(), wt.Candidate{
			Type:   wt.CandidateTypeLocalBranch,
			Target: "release/2026-02",
		}, wt.WorktreeLayoutSubdir)

		require.NoError(t, err)
		assert.Equal(t, expectedWorktreePath, worktreePath)
		runner.AssertExpectations(t)
	})

	t.Run("should create local branch worktree in custom subdir root under primary worktree", func(t *testing.T) {
		runner := new(MockRunner)
		primaryWorktreeRoot := filepath.Join(string(filepath.Separator), "Users", "me", "console", "main")
		expectedWorktreePath := filepath.Join(primaryWorktreeRoot, ".trees", "release", "2026-02")

		expectPrimaryWorktreeRootResolution(runner, primaryWorktreeRoot, ".git")
		runner.On("Run", mock.Anything, []string{"worktree", "add", expectedWorktreePath, "release/2026-02"}).Return("", "", nil).Once()

		gitClient := mustNewGitClientWithOptions(t, runner, git.Options{SubdirDir: ".trees"})

		worktreePath, err := gitClient.CreateWorktreeForBranchCandidate(t.Context(), wt.Candidate{
			Type:   wt.CandidateTypeLocalBranch,
			Target: "release/2026-02",
		}, wt.WorktreeLayoutSubdir)

		require.NoError(t, err)
		assert.Equal(t, expectedWorktreePath, worktreePath)
		runner.AssertExpectations(t)
	})

	t.Run("should flatten custom subdir root worktree path when slugify is enabled", func(t *testing.T) {
		runner := new(MockRunner)
		primaryWorktreeRoot := filepath.Join(string(filepath.Separator), "Users", "me", "console", "main")
		expectedWorktreePath := filepath.Join(primaryWorktreeRoot, ".trees", "release-2026-02")

		expectPrimaryWorktreeRootResolution(runner, primaryWorktreeRoot, ".git")
		runner.On("Run", mock.Anything, []string{"worktree", "add", expectedWorktreePath, "release/2026-02"}).Return("", "", nil).Once()

		gitClient := mustNewGitClientWithOptions(t, runner, git.Options{SubdirDir: ".trees", Slugify: true})

		worktreePath, err := gitClient.CreateWorktreeForBranchCandidate(t.Context(), wt.Candidate{
			Type:   wt.CandidateTypeLocalBranch,
			Target: "release/2026-02",
		}, wt.WorktreeLayoutSubdir)

		require.NoError(t, err)
		assert.Equal(t, expectedWorktreePath, worktreePath)
		runner.AssertExpectations(t)
	})

	t.Run("should reject invalid custom subdir root directory option", func(t *testing.T) {
		runner := new(MockRunner)
		primaryWorktreeRoot := filepath.Join(string(filepath.Separator), "Users", "me", "console", "main")

		expectPrimaryWorktreeRootResolution(runner, primaryWorktreeRoot, ".git")

		gitClient := mustNewGitClientWithOptions(t, runner, git.Options{SubdirDir: "../trees"})

		worktreePath, err := gitClient.CreateWorktreeForBranchCandidate(t.Context(), wt.Candidate{
			Type:   wt.CandidateTypeLocalBranch,
			Target: "release/2026-02",
		}, wt.WorktreeLayoutSubdir)

		require.Error(t, err)
		assert.ErrorIs(t, err, git.ErrInvalidSubdirRootDirectoryName)
		assert.Empty(t, worktreePath)
		runner.AssertExpectations(t)
	})

	t.Run("should create remote branch worktree with tracking branch arguments and collision-key naming", func(t *testing.T) {
		runner := new(MockRunner)
		workspaceDirectory := filepath.Join(string(filepath.Separator), "Users", "me", "console")
		currentWorktreeRoot := filepath.Join(workspaceDirectory, "review")
		expectedWorktreePath := filepath.Join(workspaceDirectory, "main-feature", "login-candidate")

		expectPrimaryWorktreeRootResolution(runner, currentWorktreeRoot, filepath.Join("..", "main", ".git"))
		runner.On("Run", mock.Anything, []string{"worktree", "add", "--track", "-b", "feature/login-candidate", expectedWorktreePath, "origin/feature/login"}).Return("", "", nil).Once()

		gitClient := mustNewGitClient(t, runner)

		worktreePath, err := gitClient.CreateWorktreeForBranchCandidate(t.Context(), wt.Candidate{
			Type:         wt.CandidateTypeRemoteBranch,
			Target:       "origin/feature/login",
			CollisionKey: "feature/login-candidate",
		}, wt.WorktreeLayoutSibling)

		require.NoError(t, err)
		assert.Equal(t, expectedWorktreePath, worktreePath)
		runner.AssertExpectations(t)
	})

	t.Run("should flatten remote branch collision key path when slugify is enabled", func(t *testing.T) {
		runner := new(MockRunner)
		workspaceDirectory := filepath.Join(string(filepath.Separator), "Users", "me", "console")
		currentWorktreeRoot := filepath.Join(workspaceDirectory, "review")
		expectedWorktreePath := filepath.Join(workspaceDirectory, "main-feature-login-candidate")

		expectPrimaryWorktreeRootResolution(runner, currentWorktreeRoot, filepath.Join("..", "main", ".git"))
		runner.On("Run", mock.Anything, []string{"worktree", "add", "--track", "-b", "feature/login-candidate", expectedWorktreePath, "origin/feature/login"}).Return("", "", nil).Once()

		gitClient := mustNewGitClientWithOptions(t, runner, git.Options{Slugify: true})

		worktreePath, err := gitClient.CreateWorktreeForBranchCandidate(t.Context(), wt.Candidate{
			Type:         wt.CandidateTypeRemoteBranch,
			Target:       "origin/feature/login",
			CollisionKey: "feature/login-candidate",
		}, wt.WorktreeLayoutSibling)

		require.NoError(t, err)
		assert.Equal(t, expectedWorktreePath, worktreePath)
		runner.AssertExpectations(t)
	})

	t.Run("should flatten custom sibling format separators when slugify is enabled", func(t *testing.T) {
		runner := new(MockRunner)
		workspaceDirectory := filepath.Join(string(filepath.Separator), "Users", "me", "console")
		currentWorktreeRoot := filepath.Join(workspaceDirectory, "review")
		expectedWorktreePath := filepath.Join(workspaceDirectory, "wt-feature-login-from-main")

		expectPrimaryWorktreeRootResolution(runner, currentWorktreeRoot, filepath.Join("..", "main", ".git"))
		runner.On("Run", mock.Anything, []string{"worktree", "add", expectedWorktreePath, "feature/login"}).Return("", "", nil).Once()

		gitClient := mustNewGitClientWithOptions(t, runner, git.Options{SiblingFormat: "wt/${WORKTREE}/from/${REPO}", Slugify: true})

		worktreePath, err := gitClient.CreateWorktreeForBranchCandidate(t.Context(), wt.Candidate{
			Type:   wt.CandidateTypeLocalBranch,
			Target: "feature/login",
		}, wt.WorktreeLayoutSibling)

		require.NoError(t, err)
		assert.Equal(t, expectedWorktreePath, worktreePath)
		runner.AssertExpectations(t)
	})

	t.Run("should reject traversal-like sibling format output", func(t *testing.T) {
		runner := new(MockRunner)
		workspaceDirectory := filepath.Join(string(filepath.Separator), "Users", "me", "console")
		primaryWorktreeRoot := filepath.Join(workspaceDirectory, "main")

		expectPrimaryWorktreeRootResolution(runner, primaryWorktreeRoot, ".git")

		gitClient := mustNewGitClientWithOptions(t, runner, git.Options{SiblingFormat: "../${WORKTREE}"})

		worktreePath, err := gitClient.CreateWorktreeForBranchCandidate(t.Context(), wt.Candidate{
			Type:   wt.CandidateTypeLocalBranch,
			Target: "feature/login",
		}, wt.WorktreeLayoutSibling)

		require.Error(t, err)
		assert.ErrorIs(t, err, git.ErrWorktreeDirectoryNameTraversal)
		assert.Empty(t, worktreePath)
		runner.AssertExpectations(t)
	})

	t.Run("should reject absolute-path-like sibling format output", func(t *testing.T) {
		runner := new(MockRunner)
		workspaceDirectory := filepath.Join(string(filepath.Separator), "Users", "me", "console")
		primaryWorktreeRoot := filepath.Join(workspaceDirectory, "main")

		expectPrimaryWorktreeRootResolution(runner, primaryWorktreeRoot, ".git")

		gitClient := mustNewGitClientWithOptions(t, runner, git.Options{SiblingFormat: filepath.Join(string(filepath.Separator), "tmp", "${WORKTREE}")})

		worktreePath, err := gitClient.CreateWorktreeForBranchCandidate(t.Context(), wt.Candidate{
			Type:   wt.CandidateTypeLocalBranch,
			Target: "feature/login",
		}, wt.WorktreeLayoutSibling)

		require.Error(t, err)
		assert.ErrorIs(t, err, git.ErrWorktreeDirectoryNameRelative)
		assert.Empty(t, worktreePath)
		runner.AssertExpectations(t)
	})

	t.Run("should return explicit error when slugified sibling directory name is empty", func(t *testing.T) {
		runner := new(MockRunner)
		workspaceDirectory := filepath.Join(string(filepath.Separator), "Users", "me", "console")
		primaryWorktreeRoot := filepath.Join(workspaceDirectory, "main")

		expectPrimaryWorktreeRootResolution(runner, primaryWorktreeRoot, ".git")

		gitClient := mustNewGitClientWithOptions(t, runner, git.Options{SiblingFormat: "...", Slugify: true})

		worktreePath, err := gitClient.CreateWorktreeForBranchCandidate(t.Context(), wt.Candidate{
			Type:   wt.CandidateTypeLocalBranch,
			Target: "feature/login",
		}, wt.WorktreeLayoutSibling)

		require.Error(t, err)
		assert.ErrorIs(t, err, git.ErrSlugifiedWorktreeNameEmpty)
		assert.Empty(t, worktreePath)
		runner.AssertExpectations(t)
	})

	t.Run("should return error when remote branch collision key is missing", func(t *testing.T) {
		runner := new(MockRunner)
		gitClient := mustNewGitClient(t, runner)

		worktreePath, err := gitClient.CreateWorktreeForBranchCandidate(t.Context(), wt.Candidate{
			Type:   wt.CandidateTypeRemoteBranch,
			Target: "origin/release/2026-02",
		}, wt.WorktreeLayoutSibling)

		require.Error(t, err)
		assert.ErrorIs(t, err, git.ErrRemoteBranchCollisionKeyRequired)
		assert.Empty(t, worktreePath)
	})

	t.Run("should return command error when worktree add fails", func(t *testing.T) {
		runner := new(MockRunner)
		workspaceDirectory := filepath.Join(string(filepath.Separator), "Users", "me", "console")
		primaryWorktreeRoot := filepath.Join(workspaceDirectory, "main")
		expectedWorktreePath := filepath.Join(workspaceDirectory, "main-feature", "login")
		commandErr := errors.New("git worktree add failed")

		expectPrimaryWorktreeRootResolution(runner, primaryWorktreeRoot, ".git")
		runner.On("Run", mock.Anything, []string{"worktree", "add", expectedWorktreePath, "feature/login"}).Return("", "", commandErr).Once()

		gitClient := mustNewGitClient(t, runner)

		worktreePath, err := gitClient.CreateWorktreeForBranchCandidate(t.Context(), wt.Candidate{
			Type:   wt.CandidateTypeLocalBranch,
			Target: "feature/login",
		}, wt.WorktreeLayoutSibling)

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

		worktreePath, err := gitClient.CreateWorktreeForBranchCandidate(t.Context(), wt.Candidate{
			Type:   wt.CandidateTypeLocalBranch,
			Target: "feature/login",
		}, wt.WorktreeLayoutSibling)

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

		worktreePath, err := gitClient.CreateWorktreeForBranchCandidate(t.Context(), wt.Candidate{
			Type:   wt.CandidateTypeLocalBranch,
			Target: "feature/login",
		}, wt.WorktreeLayoutSibling)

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

		worktreePath, err := gitClient.CreateWorktreeForBranchCandidate(t.Context(), wt.Candidate{
			Type:   wt.CandidateTypeLocalBranch,
			Target: "feature/login",
		}, wt.WorktreeLayoutSibling)

		require.Error(t, err)
		assert.ErrorIs(t, err, git.ErrCommonGitDirectoryMalformed)
		assert.Empty(t, worktreePath)
		runner.AssertExpectations(t)
	})

	t.Run("should return error when layout is unsupported", func(t *testing.T) {
		runner := new(MockRunner)
		gitClient := mustNewGitClient(t, runner)

		worktreePath, err := gitClient.CreateWorktreeForBranchCandidate(t.Context(), wt.Candidate{
			Type:   wt.CandidateTypeLocalBranch,
			Target: "feature/login",
		}, wt.WorktreeLayout("unknown"))

		require.Error(t, err)
		assert.ErrorIs(t, err, git.ErrUnsupportedWorktreeLayout)
		assert.Empty(t, worktreePath)
	})

	t.Run("should return error when branch candidate type is unsupported", func(t *testing.T) {
		runner := new(MockRunner)
		gitClient := mustNewGitClient(t, runner)

		worktreePath, err := gitClient.CreateWorktreeForBranchCandidate(t.Context(), wt.Candidate{
			Type:   wt.CandidateTypeWorktree,
			Target: filepath.Join(string(filepath.Separator), "Users", "me", "console", "main"),
		}, wt.WorktreeLayoutSibling)

		require.Error(t, err)
		assert.ErrorIs(t, err, git.ErrUnsupportedBranchCandidateType)
		assert.Empty(t, worktreePath)
	})

	t.Run("should return error when remote candidate target is empty", func(t *testing.T) {
		runner := new(MockRunner)
		gitClient := mustNewGitClient(t, runner)

		worktreePath, err := gitClient.CreateWorktreeForBranchCandidate(t.Context(), wt.Candidate{
			Type:         wt.CandidateTypeRemoteBranch,
			Target:       "",
			CollisionKey: "feature/login",
		}, wt.WorktreeLayoutSibling)

		require.Error(t, err)
		assert.ErrorIs(t, err, git.ErrRemoteBranchTargetRequired)
		assert.Empty(t, worktreePath)
	})
}

func Test_CreateWorktreeForNewBranch(t *testing.T) {
	t.Run("should create new-branch worktree in sibling layout anchored to primary worktree", func(t *testing.T) {
		runner := new(MockRunner)
		workspaceDirectory := filepath.Join(string(filepath.Separator), "Users", "me", "console")
		primaryWorktreeRoot := filepath.Join(workspaceDirectory, "main")
		expectedWorktreePath := filepath.Join(workspaceDirectory, "main-feature", "login")

		expectPrimaryWorktreeRootResolution(runner, primaryWorktreeRoot, ".git")
		runner.On("Run", mock.Anything, []string{"worktree", "add", "-b", "feature/login", expectedWorktreePath, "main"}).Return("", "", nil).Once()

		gitClient := mustNewGitClient(t, runner)

		worktreePath, err := gitClient.CreateWorktreeForNewBranch(t.Context(), "feature/login", "main", wt.WorktreeLayoutSibling)

		require.NoError(t, err)
		assert.Equal(t, expectedWorktreePath, worktreePath)
		runner.AssertExpectations(t)
	})

	t.Run("should create new-branch worktree in subdir layout with configured options", func(t *testing.T) {
		runner := new(MockRunner)
		primaryWorktreeRoot := filepath.Join(string(filepath.Separator), "Users", "me", "console", "main")
		expectedWorktreePath := filepath.Join(primaryWorktreeRoot, ".trees", "feature-login")

		expectPrimaryWorktreeRootResolution(runner, primaryWorktreeRoot, ".git")
		runner.On("Run", mock.Anything, []string{"worktree", "add", "-b", "feature/login", expectedWorktreePath, "origin/main"}).Return("", "", nil).Once()

		gitClient := mustNewGitClientWithOptions(t, runner, git.Options{SubdirDir: ".trees", Slugify: true})

		worktreePath, err := gitClient.CreateWorktreeForNewBranch(t.Context(), "feature/login", "origin/main", wt.WorktreeLayoutSubdir)

		require.NoError(t, err)
		assert.Equal(t, expectedWorktreePath, worktreePath)
		runner.AssertExpectations(t)
	})

	t.Run("should return error when worktree name is empty", func(t *testing.T) {
		runner := new(MockRunner)
		gitClient := mustNewGitClient(t, runner)

		worktreePath, err := gitClient.CreateWorktreeForNewBranch(t.Context(), "   ", "main", wt.WorktreeLayoutSibling)

		require.Error(t, err)
		assert.ErrorIs(t, err, git.ErrCreateWorktreeNameRequired)
		assert.Empty(t, worktreePath)
	})

	t.Run("should return error when base branch is empty", func(t *testing.T) {
		runner := new(MockRunner)
		gitClient := mustNewGitClient(t, runner)

		worktreePath, err := gitClient.CreateWorktreeForNewBranch(t.Context(), "feature/login", "   ", wt.WorktreeLayoutSibling)

		require.Error(t, err)
		assert.ErrorIs(t, err, git.ErrCreateWorktreeBaseBranchRequired)
		assert.Empty(t, worktreePath)
	})

	t.Run("should return error when layout is unsupported", func(t *testing.T) {
		runner := new(MockRunner)
		gitClient := mustNewGitClient(t, runner)

		worktreePath, err := gitClient.CreateWorktreeForNewBranch(t.Context(), "feature/login", "main", wt.WorktreeLayout("unsupported"))

		require.Error(t, err)
		assert.ErrorIs(t, err, git.ErrUnsupportedWorktreeLayout)
		assert.Empty(t, worktreePath)
	})

	t.Run("should return command error when worktree add fails", func(t *testing.T) {
		runner := new(MockRunner)
		workspaceDirectory := filepath.Join(string(filepath.Separator), "Users", "me", "console")
		primaryWorktreeRoot := filepath.Join(workspaceDirectory, "main")
		expectedWorktreePath := filepath.Join(workspaceDirectory, "main-feature", "login")
		commandErr := errors.New("git worktree add failed")

		expectPrimaryWorktreeRootResolution(runner, primaryWorktreeRoot, ".git")
		runner.On("Run", mock.Anything, []string{"worktree", "add", "-b", "feature/login", expectedWorktreePath, "main"}).Return("", "", commandErr).Once()

		gitClient := mustNewGitClient(t, runner)

		worktreePath, err := gitClient.CreateWorktreeForNewBranch(t.Context(), "feature/login", "main", wt.WorktreeLayoutSibling)

		require.Error(t, err)
		assert.ErrorContains(t, err, "git worktree add")
		assert.ErrorIs(t, err, commandErr)
		assert.Empty(t, worktreePath)
		runner.AssertExpectations(t)
	})
}

func mustNewGitClient(t *testing.T, runner *MockRunner) *git.Client {
	t.Helper()

	gitClient, err := git.New(git.Deps{Runner: runner, Logger: logger.NewNoop()}, git.Options{})
	require.NoError(t, err)

	return gitClient
}

func mustNewGitClientWithOptions(t *testing.T, runner *MockRunner, options git.Options) *git.Client {
	t.Helper()

	gitClient, err := git.New(git.Deps{Runner: runner, Logger: logger.NewNoop()}, options)
	require.NoError(t, err)

	return gitClient
}

func expectPrimaryWorktreeRootResolution(runner *MockRunner, currentWorktreeRoot string, commonGitDirectory string) {
	runner.On("Run", mock.Anything, []string{"-C", ".", "rev-parse", "--show-toplevel"}).Return(currentWorktreeRoot+"\n", "", nil).Once()
	runner.On("Run", mock.Anything, []string{"-C", currentWorktreeRoot, "rev-parse", "--git-common-dir"}).Return(commonGitDirectory+"\n", "", nil).Once()
}
