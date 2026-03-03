package git_test

import (
	"testing"

	"github.com/apzelos/wt"
	"github.com/apzelos/wt/internal/git"
	"github.com/apzelos/wt/internal/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func Test_ListWorktrees(t *testing.T) {
	tests := []struct {
		name   string
		stdout string
		want   []wt.Candidate
	}{
		{
			name: "should parse single worktree output",
			stdout: `worktree /home/username/project
HEAD abc123def456
branch refs/heads/main

`,
			want: []wt.Candidate{
				{
					Type:         wt.CandidateTypeWorktree,
					Display:      "main",
					Target:       "/home/username/project",
					CollisionKey: "main",
					Terms: []wt.MatchTerm{
						{Value: "main", Source: wt.MatchTermSourceBranch},
						{Value: "project", Source: wt.MatchTermSourceDirectory},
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
			want: []wt.Candidate{
				{
					Type:         wt.CandidateTypeWorktree,
					Display:      "main",
					Target:       "/home/username/project",
					CollisionKey: "main",
					Terms: []wt.MatchTerm{
						{Value: "main", Source: wt.MatchTermSourceBranch},
						{Value: "project", Source: wt.MatchTermSourceDirectory},
					},
				},
				{
					Type:         wt.CandidateTypeWorktree,
					Display:      "issue-123",
					Target:       "/home/username/project-issue-123",
					CollisionKey: "issue-123",
					Terms: []wt.MatchTerm{
						{Value: "issue-123", Source: wt.MatchTermSourceBranch},
						{Value: "project-issue-123", Source: wt.MatchTermSourceDirectory},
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
			want: []wt.Candidate{
				{
					Type:         wt.CandidateTypeWorktree,
					Display:      "main",
					Target:       "/home/username/project",
					CollisionKey: "main",
					Terms: []wt.MatchTerm{
						{Value: "main", Source: wt.MatchTermSourceBranch},
						{Value: "project", Source: wt.MatchTermSourceDirectory},
					},
				},
				{
					Type:         wt.CandidateTypeWorktree,
					Display:      "issue-123",
					Target:       "/home/username/project-issue-123",
					CollisionKey: "issue-123",
					Terms: []wt.MatchTerm{
						{Value: "issue-123", Source: wt.MatchTermSourceBranch},
						{Value: "project-issue-123", Source: wt.MatchTermSourceDirectory},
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
			want: []wt.Candidate{
				{
					Type:         wt.CandidateTypeWorktree,
					Display:      "main",
					Target:       "/home/username/project",
					CollisionKey: "main",
					Terms: []wt.MatchTerm{
						{Value: "main", Source: wt.MatchTermSourceBranch},
						{Value: "project", Source: wt.MatchTermSourceDirectory},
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
			want: []wt.Candidate{
				{
					Type:         wt.CandidateTypeWorktree,
					Display:      "main",
					Target:       "/home/username/main",
					CollisionKey: "main",
					Terms: []wt.MatchTerm{
						{Value: "main", Source: wt.MatchTermSourceBranch},
					},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runner := new(MockRunner)
			runner.On("Run", mock.Anything, mock.Anything).Return(tt.stdout, "", nil)

			gitClient, err := git.New(git.Deps{Runner: runner, Logger: logger.NewNoop()}, git.Options{})
			require.NoError(t, err)

			got, err := gitClient.ListWorktrees(t.Context())

			assert.NoError(t, err)
			assert.Equal(t, tt.want, got)
			runner.AssertExpectations(t)
		})
	}
}
