package git_test

import (
	"testing"

	"github.com/apzelos/zw/internal/git"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func Test_ListWorktrees(t *testing.T) {
	tests := []struct {
		name   string
		stdout string
		want   []git.Worktree
	}{
		{
			name: "should parse single worktree output",
			stdout: `worktree /home/username/project
HEAD abc123def456
branch refs/heads/main

`,
			want: []git.Worktree{
				{
					Path:   "/home/username/project",
					Branch: "refs/heads/main",
				},
			},
		},
		{
			name: "should parse multiple worktree output",
			stdout: `worktree /home/username/project
HEAD abc123def456
branch refs/heads/main

worktree /home/username/project-issue-123
HEAD def456abc123
branch refs/heads/issue-123

`,
			want: []git.Worktree{
				{
					Path:   "/home/username/project",
					Branch: "refs/heads/main",
				},
				{
					Path:   "/home/username/project-issue-123",
					Branch: "refs/heads/issue-123",
				},
			},
		},
		{
			name: "should parse output without trailing new line",
			stdout: `worktree /home/username/project
HEAD abc123def456
branch refs/heads/main

worktree /home/username/project-issue-123
HEAD def456abc123
branch refs/heads/issue-123`,
			want: []git.Worktree{
				{
					Path:   "/home/username/project",
					Branch: "refs/heads/main",
				},
				{
					Path:   "/home/username/project-issue-123",
					Branch: "refs/heads/issue-123",
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runner := new(MockRunner)
			runner.On("Run", mock.Anything, mock.Anything).Return(tt.stdout, "", nil)

			gitClient := git.New(git.WithRunner(runner))

			got, err := gitClient.ListWorktrees(t.Context())

			assert.NoError(t, err)
			assert.Equal(t, tt.want, got)
			runner.AssertExpectations(t)
		})
	}
}
