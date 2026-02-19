package git_test

import (
	"testing"

	"github.com/apzelos/zw"
	"github.com/apzelos/zw/internal/git"
	"github.com/apzelos/zw/internal/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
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
					Type:         zw.CandidateTypeWorktree,
					Display:      "main",
					Target:       "/home/username/project",
					CollisionKey: "main",
					Terms: []zw.MatchTerm{
						{Value: "main", Source: zw.MatchTermSourceBranch},
						{Value: "project", Source: zw.MatchTermSourceDirectory},
					},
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
					Type:         zw.CandidateTypeWorktree,
					Display:      "main",
					Target:       "/home/username/project",
					CollisionKey: "main",
					Terms: []zw.MatchTerm{
						{Value: "main", Source: zw.MatchTermSourceBranch},
						{Value: "project", Source: zw.MatchTermSourceDirectory},
					},
				},
				{
					Type:         zw.CandidateTypeWorktree,
					Display:      "issue-123",
					Target:       "/home/username/project-issue-123",
					CollisionKey: "issue-123",
					Terms: []zw.MatchTerm{
						{Value: "issue-123", Source: zw.MatchTermSourceBranch},
						{Value: "project-issue-123", Source: zw.MatchTermSourceDirectory},
					},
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
					Type:         zw.CandidateTypeWorktree,
					Display:      "main",
					Target:       "/home/username/project",
					CollisionKey: "main",
					Terms: []zw.MatchTerm{
						{Value: "main", Source: zw.MatchTermSourceBranch},
						{Value: "project", Source: zw.MatchTermSourceDirectory},
					},
				},
				{
					Type:         zw.CandidateTypeWorktree,
					Display:      "issue-123",
					Target:       "/home/username/project-issue-123",
					CollisionKey: "issue-123",
					Terms: []zw.MatchTerm{
						{Value: "issue-123", Source: zw.MatchTermSourceBranch},
						{Value: "project-issue-123", Source: zw.MatchTermSourceDirectory},
					},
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
					Type:         zw.CandidateTypeWorktree,
					Display:      "main",
					Target:       "/home/username/project",
					CollisionKey: "main",
					Terms: []zw.MatchTerm{
						{Value: "main", Source: zw.MatchTermSourceBranch},
						{Value: "project", Source: zw.MatchTermSourceDirectory},
					},
				},
			},
		},
		{
			name: "should deduplicate identical terms from different sources",
			stdout: `worktree /home/username/main
HEAD abc123def456
branch refs/heads/main

`,
			want: []zw.Candidate{
				{
					Type:         zw.CandidateTypeWorktree,
					Display:      "main",
					Target:       "/home/username/main",
					CollisionKey: "main",
					Terms: []zw.MatchTerm{
						{Value: "main", Source: zw.MatchTermSourceBranch},
					},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runner := new(MockRunner)
			runner.On("Run", mock.Anything, mock.Anything).Return(tt.stdout, "", nil)

			gitClient, err := git.New(git.Deps{Runner: runner, Logger: logger.NewNoop()})
			require.NoError(t, err)

			got, err := gitClient.ListWorktrees(t.Context())

			assert.NoError(t, err)
			assert.Equal(t, tt.want, got)
			runner.AssertExpectations(t)
		})
	}
}
