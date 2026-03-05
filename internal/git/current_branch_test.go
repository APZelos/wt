package git_test

import (
	"errors"
	"testing"

	"github.com/apzelos/wt/internal/git"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func Test_CurrentBranch(t *testing.T) {
	t.Run("should resolve current branch from git symbolic-ref output", func(t *testing.T) {
		runner := new(MockRunner)
		runner.On("Run", mock.Anything, []string{"symbolic-ref", "--quiet", "--short", "HEAD"}).Return(" main\n", "", nil).Once()

		gitClient := mustNewGitClient(t, runner)

		branchName, err := gitClient.CurrentBranch(t.Context())

		require.NoError(t, err)
		assert.Equal(t, "main", branchName)
		runner.AssertExpectations(t)
	})

	t.Run("should return detached-head error when symbolic-ref exits with code 1", func(t *testing.T) {
		runner := new(MockRunner)
		detachedHeadErr := &git.CommandError{
			Args:     []string{"symbolic-ref", "--quiet", "--short", "HEAD"},
			ExitCode: 1,
			Err:      errors.New("exit status 1"),
		}
		runner.On("Run", mock.Anything, []string{"symbolic-ref", "--quiet", "--short", "HEAD"}).Return("", "", detachedHeadErr).Once()

		gitClient := mustNewGitClient(t, runner)

		branchName, err := gitClient.CurrentBranch(t.Context())

		require.Error(t, err)
		assert.ErrorIs(t, err, git.ErrCurrentBranchDetachedHead)
		assert.Empty(t, branchName)
		runner.AssertExpectations(t)
	})

	t.Run("should return error when symbolic-ref output is empty", func(t *testing.T) {
		runner := new(MockRunner)
		runner.On("Run", mock.Anything, []string{"symbolic-ref", "--quiet", "--short", "HEAD"}).Return("   ", "", nil).Once()

		gitClient := mustNewGitClient(t, runner)

		branchName, err := gitClient.CurrentBranch(t.Context())

		require.Error(t, err)
		assert.ErrorIs(t, err, git.ErrCurrentBranchRequired)
		assert.Empty(t, branchName)
		runner.AssertExpectations(t)
	})

	t.Run("should wrap runner error when symbolic-ref exits with non-detached status", func(t *testing.T) {
		runner := new(MockRunner)
		commandErr := &git.CommandError{
			Args:     []string{"symbolic-ref", "--quiet", "--short", "HEAD"},
			ExitCode: 128,
			Stderr:   []byte("fatal: not a git repository"),
			Err:      errors.New("exit status 128"),
		}
		runner.On("Run", mock.Anything, []string{"symbolic-ref", "--quiet", "--short", "HEAD"}).Return("", "fatal: not a git repository", commandErr).Once()

		gitClient := mustNewGitClient(t, runner)

		branchName, err := gitClient.CurrentBranch(t.Context())

		require.Error(t, err)
		assert.ErrorContains(t, err, "run git symbolic-ref --quiet --short HEAD")
		assert.ErrorIs(t, err, commandErr)
		assert.Empty(t, branchName)
		runner.AssertExpectations(t)
	})
}
