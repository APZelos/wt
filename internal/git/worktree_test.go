package git_test

import (
	"testing"

	"github.com/apzelos/zw"
	"github.com/apzelos/zw/internal/git"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func Test_ListWorktrees(t *testing.T) {
	tests := []struct {
		name   string
		stdout string
		want   []zw.Candidate
	}{
		{
			name: "should parse single worktree output",
			stdout: `worktree /home/username/project
HEAD abc123def456
branch refs/heads/main

`,
			want: []zw.Candidate{
				{
					Type: zw.CandidateTypeWorktree,
					Name: "main",
					Ref:  "/home/username/project",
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
			want: []zw.Candidate{
				{
					Type: zw.CandidateTypeWorktree,
					Name: "main",
					Ref:  "/home/username/project",
				},
				{
					Type: zw.CandidateTypeWorktree,
					Name: "issue-123",
					Ref:  "/home/username/project-issue-123",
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
			want: []zw.Candidate{
				{
					Type: zw.CandidateTypeWorktree,
					Name: "main",
					Ref:  "/home/username/project",
				},
				{
					Type: zw.CandidateTypeWorktree,
					Name: "issue-123",
					Ref:  "/home/username/project-issue-123",
				},
			},
		},
		{
			name: "should ignore detached worktrees",
			stdout: `worktree /home/username/project
HEAD abc123def456
branch refs/heads/main

worktree /home/username/project-experiment
HEAD 999999999999
detached

`,
			want: []zw.Candidate{
				{
					Type: zw.CandidateTypeWorktree,
					Name: "main",
					Ref:  "/home/username/project",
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
