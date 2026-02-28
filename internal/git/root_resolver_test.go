package git_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/apzelos/wt/internal/git"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func Test_NewRootResolver(t *testing.T) {
	t.Run("should return constructor error when runner dependency is missing", func(t *testing.T) {
		resolver, err := git.NewRootResolver(git.RootResolverDeps{})

		require.Error(t, err)
		assert.ErrorIs(t, err, git.ErrRootResolverRunnerRequired)
		assert.Nil(t, resolver)
	})

	t.Run("should create resolver when runner dependency is provided", func(t *testing.T) {
		resolver, err := git.NewRootResolver(git.RootResolverDeps{Runner: &MockRunner{}})

		require.NoError(t, err)
		assert.NotNil(t, resolver)
	})
}

func Test_RootResolver_FindWorktreeRoot(t *testing.T) {
	t.Run("should resolve worktree root from git rev-parse output", func(t *testing.T) {
		startDirectory := filepath.Join(t.TempDir(), "console", "review")

		runner := new(MockRunner)
		runner.On("Run", mock.Anything, []string{"-C", startDirectory, "rev-parse", "--show-toplevel"}).Return(startDirectory+"\n", "", nil)

		resolver, err := git.NewRootResolver(git.RootResolverDeps{Runner: runner})
		require.NoError(t, err)

		worktreeRoot, err := resolver.FindWorktreeRoot(t.Context(), startDirectory)

		require.NoError(t, err)
		assert.Equal(t, filepath.Clean(startDirectory), worktreeRoot)
		runner.AssertExpectations(t)
	})

	t.Run("should return not found error when rev-parse reports non-repository directory", func(t *testing.T) {
		startDirectory := filepath.Join(t.TempDir(), "outside")
		notRepositoryError := &git.CommandError{
			Args:     []string{"-C", startDirectory, "rev-parse", "--show-toplevel"},
			ExitCode: 128,
			Stderr:   []byte("fatal: not a git repository (or any of the parent directories): .git\n"),
			Err:      errors.New("exit status 128"),
		}

		runner := new(MockRunner)
		runner.On("Run", mock.Anything, []string{"-C", startDirectory, "rev-parse", "--show-toplevel"}).Return("", string(notRepositoryError.Stderr), notRepositoryError)

		resolver, err := git.NewRootResolver(git.RootResolverDeps{Runner: runner})
		require.NoError(t, err)

		worktreeRoot, err := resolver.FindWorktreeRoot(t.Context(), startDirectory)

		require.Error(t, err)
		assert.ErrorIs(t, err, git.ErrWorktreeRootNotFound)
		assert.Empty(t, worktreeRoot)
		runner.AssertExpectations(t)
	})

	t.Run("should return rev-parse error when command fails for reasons unrelated to repository discovery", func(t *testing.T) {
		startDirectory := t.TempDir()

		runner := new(MockRunner)
		runner.On("Run", mock.Anything, []string{"-C", startDirectory, "rev-parse", "--show-toplevel"}).Return("", "", errors.New("git execution failed"))

		resolver, err := git.NewRootResolver(git.RootResolverDeps{Runner: runner})
		require.NoError(t, err)

		worktreeRoot, err := resolver.FindWorktreeRoot(t.Context(), startDirectory)

		require.Error(t, err)
		assert.ErrorContains(t, err, "git rev-parse --show-toplevel")
		assert.NotErrorIs(t, err, git.ErrWorktreeRootNotFound)
		assert.Empty(t, worktreeRoot)
		runner.AssertExpectations(t)
	})
	t.Run("should use caller context when resolving worktree root", func(t *testing.T) {
		startDirectory := filepath.Join(t.TempDir(), "console", "review")
		callContext, cancel := context.WithCancel(t.Context())
		defer cancel()

		runner := new(MockRunner)
		runner.On("Run", callContext, []string{"-C", startDirectory, "rev-parse", "--show-toplevel"}).Return(startDirectory+"\n", "", nil)

		resolver, err := git.NewRootResolver(git.RootResolverDeps{Runner: runner})
		require.NoError(t, err)

		worktreeRoot, err := resolver.FindWorktreeRoot(callContext, startDirectory)

		require.NoError(t, err)
		assert.Equal(t, filepath.Clean(startDirectory), worktreeRoot)
		runner.AssertExpectations(t)
	})

	t.Run("should propagate cancellation error when caller context is cancelled", func(t *testing.T) {
		startDirectory := filepath.Join(t.TempDir(), "console", "review")
		callContext, cancel := context.WithCancel(t.Context())
		cancel()

		runner := new(MockRunner)
		runner.On("Run", callContext, []string{"-C", startDirectory, "rev-parse", "--show-toplevel"}).Return("", "", context.Canceled)

		resolver, err := git.NewRootResolver(git.RootResolverDeps{Runner: runner})
		require.NoError(t, err)

		worktreeRoot, err := resolver.FindWorktreeRoot(callContext, startDirectory)

		require.Error(t, err)
		assert.ErrorIs(t, err, context.Canceled)
		assert.Empty(t, worktreeRoot)
		runner.AssertExpectations(t)
	})
}

func Test_RootResolver_FindPrimaryWorktreeRoot(t *testing.T) {
	t.Run("should resolve primary worktree root from relative common git directory", func(t *testing.T) {
		worktreeRoot := filepath.Join(t.TempDir(), "console", "review")

		runner := new(MockRunner)
		runner.On("Run", mock.Anything, []string{"-C", worktreeRoot, "rev-parse", "--git-common-dir"}).Return("../main/.git\n", "", nil)

		resolver, err := git.NewRootResolver(git.RootResolverDeps{Runner: runner})
		require.NoError(t, err)

		primaryWorktreeRoot, err := resolver.FindPrimaryWorktreeRoot(t.Context(), worktreeRoot)

		require.NoError(t, err)
		assert.Equal(t, filepath.Join(filepath.Dir(worktreeRoot), "main"), primaryWorktreeRoot)
		runner.AssertExpectations(t)
	})

	t.Run("should return rev-parse error when common git directory command fails", func(t *testing.T) {
		worktreeRoot := filepath.Join(t.TempDir(), "console", "review")
		runErr := errors.New("git command failed")

		runner := new(MockRunner)
		runner.On("Run", mock.Anything, []string{"-C", worktreeRoot, "rev-parse", "--git-common-dir"}).Return("", "", runErr)

		resolver, err := git.NewRootResolver(git.RootResolverDeps{Runner: runner})
		require.NoError(t, err)

		primaryWorktreeRoot, err := resolver.FindPrimaryWorktreeRoot(t.Context(), worktreeRoot)

		require.Error(t, err)
		assert.ErrorContains(t, err, "git rev-parse --git-common-dir")
		assert.ErrorIs(t, err, runErr)
		assert.Empty(t, primaryWorktreeRoot)
		runner.AssertExpectations(t)
	})

	t.Run("should return error when common git directory is not .git", func(t *testing.T) {
		worktreeRoot := filepath.Join(t.TempDir(), "console", "review")

		runner := new(MockRunner)
		runner.On("Run", mock.Anything, []string{"-C", worktreeRoot, "rev-parse", "--git-common-dir"}).Return("../main/git\n", "", nil)

		resolver, err := git.NewRootResolver(git.RootResolverDeps{Runner: runner})
		require.NoError(t, err)

		primaryWorktreeRoot, err := resolver.FindPrimaryWorktreeRoot(t.Context(), worktreeRoot)

		require.Error(t, err)
		assert.ErrorIs(t, err, git.ErrCommonGitDirectoryMalformed)
		assert.Empty(t, primaryWorktreeRoot)
		runner.AssertExpectations(t)
	})
	t.Run("should use caller context when resolving primary worktree root", func(t *testing.T) {
		worktreeRoot := filepath.Join(t.TempDir(), "console", "review")
		callContext, cancel := context.WithCancel(t.Context())
		defer cancel()

		runner := new(MockRunner)
		runner.On("Run", callContext, []string{"-C", worktreeRoot, "rev-parse", "--git-common-dir"}).Return("../main/.git\n", "", nil)

		resolver, err := git.NewRootResolver(git.RootResolverDeps{Runner: runner})
		require.NoError(t, err)

		primaryWorktreeRoot, err := resolver.FindPrimaryWorktreeRoot(callContext, worktreeRoot)

		require.NoError(t, err)
		assert.Equal(t, filepath.Join(filepath.Dir(worktreeRoot), "main"), primaryWorktreeRoot)
		runner.AssertExpectations(t)
	})
}
