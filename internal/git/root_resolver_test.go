package git_test

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/apzelos/zw/internal/git"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func Test_NewRootResolver(t *testing.T) {
	t.Run("should return constructor error when runner dependency is missing", func(t *testing.T) {
		resolver, err := git.NewRootResolver(git.RootResolverDeps{})

		require.Error(t, err)
		assert.ErrorContains(t, err, "runner is required")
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

		worktreeRoot, err := resolver.FindWorktreeRoot(startDirectory)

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

		worktreeRoot, err := resolver.FindWorktreeRoot(startDirectory)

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

		worktreeRoot, err := resolver.FindWorktreeRoot(startDirectory)

		require.Error(t, err)
		assert.ErrorContains(t, err, "git rev-parse --show-toplevel")
		assert.NotErrorIs(t, err, git.ErrWorktreeRootNotFound)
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

		primaryWorktreeRoot, ok := resolver.FindPrimaryWorktreeRoot(worktreeRoot)

		require.True(t, ok)
		assert.Equal(t, filepath.Join(filepath.Dir(worktreeRoot), "main"), primaryWorktreeRoot)
		runner.AssertExpectations(t)
	})

	t.Run("should skip primary worktree discovery when rev-parse fails", func(t *testing.T) {
		worktreeRoot := filepath.Join(t.TempDir(), "console", "review")

		runner := new(MockRunner)
		runner.On("Run", mock.Anything, []string{"-C", worktreeRoot, "rev-parse", "--git-common-dir"}).Return("", "", errors.New("git command failed"))

		resolver, err := git.NewRootResolver(git.RootResolverDeps{Runner: runner})
		require.NoError(t, err)

		primaryWorktreeRoot, ok := resolver.FindPrimaryWorktreeRoot(worktreeRoot)

		assert.False(t, ok)
		assert.Empty(t, primaryWorktreeRoot)
		runner.AssertExpectations(t)
	})

	t.Run("should skip primary worktree discovery when common git directory is not .git", func(t *testing.T) {
		worktreeRoot := filepath.Join(t.TempDir(), "console", "review")

		runner := new(MockRunner)
		runner.On("Run", mock.Anything, []string{"-C", worktreeRoot, "rev-parse", "--git-common-dir"}).Return("../main/git\n", "", nil)

		resolver, err := git.NewRootResolver(git.RootResolverDeps{Runner: runner})
		require.NoError(t, err)

		primaryWorktreeRoot, ok := resolver.FindPrimaryWorktreeRoot(worktreeRoot)

		assert.False(t, ok)
		assert.Empty(t, primaryWorktreeRoot)
		runner.AssertExpectations(t)
	})
}
