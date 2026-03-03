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

func Test_ListLocalBranches(t *testing.T) {
	tests := []struct {
		name   string
		stdout string
		want   []wt.Candidate
	}{
		{
			name: "should parse local branch refs into branch candidates",
			stdout: `refs/heads/main
refs/heads/feature/login
`,
			want: []wt.Candidate{
				{
					Type:         wt.CandidateTypeLocalBranch,
					Display:      "main",
					Target:       "main",
					CollisionKey: "main",
					Terms: []wt.MatchTerm{
						{Value: "main", Source: wt.MatchTermSourceBranch},
					},
				},
				{
					Type:         wt.CandidateTypeLocalBranch,
					Display:      "feature/login",
					Target:       "feature/login",
					CollisionKey: "feature/login",
					Terms: []wt.MatchTerm{
						{Value: "feature/login", Source: wt.MatchTermSourceBranch},
					},
				},
			},
		},
		{
			name: "should normalize local branch refs and skip empty lines",
			stdout: `  refs/heads/main  

 refs/heads/release/2026-02 
refs/heads/
`,
			want: []wt.Candidate{
				{
					Type:         wt.CandidateTypeLocalBranch,
					Display:      "main",
					Target:       "main",
					CollisionKey: "main",
					Terms: []wt.MatchTerm{
						{Value: "main", Source: wt.MatchTermSourceBranch},
					},
				},
				{
					Type:         wt.CandidateTypeLocalBranch,
					Display:      "release/2026-02",
					Target:       "release/2026-02",
					CollisionKey: "release/2026-02",
					Terms: []wt.MatchTerm{
						{Value: "release/2026-02", Source: wt.MatchTermSourceBranch},
					},
				},
			},
		},
		{
			name: "should keep non-reference branch names as tolerant pass-through",
			stdout: `  main
  feature/login  
`,
			want: []wt.Candidate{
				{
					Type:         wt.CandidateTypeLocalBranch,
					Display:      "main",
					Target:       "main",
					CollisionKey: "main",
					Terms: []wt.MatchTerm{
						{Value: "main", Source: wt.MatchTermSourceBranch},
					},
				},
				{
					Type:         wt.CandidateTypeLocalBranch,
					Display:      "feature/login",
					Target:       "feature/login",
					CollisionKey: "feature/login",
					Terms: []wt.MatchTerm{
						{Value: "feature/login", Source: wt.MatchTermSourceBranch},
					},
				},
			},
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			runner := new(MockRunner)
			runner.On("Run", mock.Anything, []string{"for-each-ref", "--format=%(refname)", "refs/heads"}).Return(testCase.stdout, "", nil)

			gitClient, err := git.New(git.Deps{Runner: runner, Logger: logger.NewNoop()}, git.Options{})
			require.NoError(t, err)

			got, err := gitClient.ListLocalBranches(t.Context())

			assert.NoError(t, err)
			assert.Equal(t, testCase.want, got)
			runner.AssertExpectations(t)
		})
	}

	t.Run("should return command error when local branch listing fails", func(t *testing.T) {
		runErr := errors.New("git command failed")
		runner := new(MockRunner)
		runner.On("Run", mock.Anything, []string{"for-each-ref", "--format=%(refname)", "refs/heads"}).Return("", "", runErr)

		gitClient, err := git.New(git.Deps{Runner: runner, Logger: logger.NewNoop()}, git.Options{})
		require.NoError(t, err)

		got, err := gitClient.ListLocalBranches(t.Context())

		require.Error(t, err)
		assert.ErrorIs(t, err, runErr)
		assert.Nil(t, got)
		runner.AssertExpectations(t)
	})
}
