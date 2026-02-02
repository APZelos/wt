package git_test

import (
	"testing"

	"github.com/apzelos/zw/internal/git"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func Test_ListWorktrees(t *testing.T) {
	t.Run("should parse single worktree output", func(t *testing.T) {
		runner := new(MockRunner)
		runner.On("Run", mock.Anything, mock.Anything).Return(`worktree /home/username/project
HEAD abc123def456
branch refs/heads/main

`, "", nil)

		gitClient := git.New(git.WithRunner(runner))

		got, err := gitClient.ListWorktrees(t.Context())
		want := []git.Worktree{
			{
				Path:   "/home/username/project",
				Branch: "refs/heads/main",
			},
		}

		assert.NoError(t, err)
		assert.Equal(t, want, got)
	})

	t.Run("should parse multiple worktree output", func(t *testing.T) {
		runner := new(MockRunner)
		runner.On("Run", mock.Anything, mock.Anything).Return(`worktree /home/username/project
HEAD abc123def456
branch refs/heads/main

worktree /home/username/project-issue-123
HEAD def456abc123
branch refs/heads/issue-123

	 `, "", nil)

		gitClient := git.New(git.WithRunner(runner))

		got, err := gitClient.ListWorktrees(t.Context())
		want := []git.Worktree{
			{
				Path:   "/home/username/project",
				Branch: "refs/heads/main",
			},
			{
				Path:   "/home/username/project-issue-123",
				Branch: "refs/heads/issue-123",
			},
		}

		assert.NoError(t, err)
		assert.Equal(t, want, got)
	})

	t.Run("should parse output without trailing new line", func(t *testing.T) {
		runner := new(MockRunner)
		runner.On("Run", mock.Anything, mock.Anything).Return(`worktree /home/username/project
HEAD abc123def456
branch refs/heads/main

worktree /home/username/project-issue-123
HEAD def456abc123
branch refs/heads/issue-123`, "", nil)

		gitClient := git.New(git.WithRunner(runner))

		got, err := gitClient.ListWorktrees(t.Context())
		want := []git.Worktree{
			{
				Path:   "/home/username/project",
				Branch: "refs/heads/main",
			},
			{
				Path:   "/home/username/project-issue-123",
				Branch: "refs/heads/issue-123",
			},
		}

		assert.NoError(t, err)
		assert.Equal(t, want, got)

	})
}
