package git_test

import (
	"errors"
	"testing"

	"github.com/apzelos/wt"
	"github.com/apzelos/wt/internal/git"
	"github.com/apzelos/wt/internal/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func Test_ListRemoteBranches(t *testing.T) {
	tests := []struct {
		name   string
		stdout string
		want   []wt.Candidate
	}{
		{
			name: "should parse remote branch refs into branch candidates",
			stdout: `refs/remotes/origin/main
refs/remotes/upstream/feature/login
`,
			want: []wt.Candidate{
				{
					Type:         wt.CandidateTypeRemoteBranch,
					Display:      "origin/main",
					Target:       "origin/main",
					CollisionKey: "main",
					Terms: []wt.MatchTerm{
						{Value: "origin/main", Source: wt.MatchTermSourceBranch},
						{Value: "main", Source: wt.MatchTermSourceBranch},
					},
				},
				{
					Type:         wt.CandidateTypeRemoteBranch,
					Display:      "upstream/feature/login",
					Target:       "upstream/feature/login",
					CollisionKey: "feature/login",
					Terms: []wt.MatchTerm{
						{Value: "upstream/feature/login", Source: wt.MatchTermSourceBranch},
						{Value: "feature/login", Source: wt.MatchTermSourceBranch},
					},
				},
			},
		},
		{
			name: "should normalize refs and filter symbolic remote refs",
			stdout: `  refs/remotes/origin/main  

 refs/remotes/origin/HEAD
 refs/remotes/upstream/release/2026-02
 refs/remotes/upstream/HEAD
 refs/remotes/origin/HEAD-upgrade
`,
			want: []wt.Candidate{
				{
					Type:         wt.CandidateTypeRemoteBranch,
					Display:      "origin/main",
					Target:       "origin/main",
					CollisionKey: "main",
					Terms: []wt.MatchTerm{
						{Value: "origin/main", Source: wt.MatchTermSourceBranch},
						{Value: "main", Source: wt.MatchTermSourceBranch},
					},
				},
				{
					Type:         wt.CandidateTypeRemoteBranch,
					Display:      "upstream/release/2026-02",
					Target:       "upstream/release/2026-02",
					CollisionKey: "release/2026-02",
					Terms: []wt.MatchTerm{
						{Value: "upstream/release/2026-02", Source: wt.MatchTermSourceBranch},
						{Value: "release/2026-02", Source: wt.MatchTermSourceBranch},
					},
				},
				{
					Type:         wt.CandidateTypeRemoteBranch,
					Display:      "origin/HEAD-upgrade",
					Target:       "origin/HEAD-upgrade",
					CollisionKey: "HEAD-upgrade",
					Terms: []wt.MatchTerm{
						{Value: "origin/HEAD-upgrade", Source: wt.MatchTermSourceBranch},
						{Value: "HEAD-upgrade", Source: wt.MatchTermSourceBranch},
					},
				},
			},
		},
		{
			name: "should keep non reference remote names as tolerant pass through",
			stdout: `  origin/main
  upstream/feature/login  
`,
			want: []wt.Candidate{
				{
					Type:         wt.CandidateTypeRemoteBranch,
					Display:      "origin/main",
					Target:       "origin/main",
					CollisionKey: "main",
					Terms: []wt.MatchTerm{
						{Value: "origin/main", Source: wt.MatchTermSourceBranch},
						{Value: "main", Source: wt.MatchTermSourceBranch},
					},
				},
				{
					Type:         wt.CandidateTypeRemoteBranch,
					Display:      "upstream/feature/login",
					Target:       "upstream/feature/login",
					CollisionKey: "feature/login",
					Terms: []wt.MatchTerm{
						{Value: "upstream/feature/login", Source: wt.MatchTermSourceBranch},
						{Value: "feature/login", Source: wt.MatchTermSourceBranch},
					},
				},
			},
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			runner := new(MockRunner)
			runner.On("Run", mock.Anything, []string{"for-each-ref", "--format=%(refname)", "refs/remotes"}).Return(testCase.stdout, "", nil)

			gitClient, err := git.New(git.Deps{Runner: runner, Logger: logger.NewNoop()}, git.Options{})
			require.NoError(t, err)

			got, err := gitClient.ListRemoteBranches(t.Context())

			assert.NoError(t, err)
			assert.Equal(t, testCase.want, got)
			runner.AssertExpectations(t)
		})
	}

	t.Run("should return command error when remote branch listing fails", func(t *testing.T) {
		runErr := errors.New("git command failed")
		runner := new(MockRunner)
		runner.On("Run", mock.Anything, []string{"for-each-ref", "--format=%(refname)", "refs/remotes"}).Return("", "", runErr)

		gitClient, err := git.New(git.Deps{Runner: runner, Logger: logger.NewNoop()}, git.Options{})
		require.NoError(t, err)

		got, err := gitClient.ListRemoteBranches(t.Context())

		require.Error(t, err)
		assert.ErrorIs(t, err, runErr)
		assert.Nil(t, got)
		runner.AssertExpectations(t)
	})
}
