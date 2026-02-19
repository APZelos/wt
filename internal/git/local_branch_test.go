package git_test

import (
	"errors"
	"testing"

	"github.com/apzelos/zw"
	"github.com/apzelos/zw/internal/git"
	"github.com/apzelos/zw/internal/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func Test_ListLocalBranches(t *testing.T) {
	tests := []struct {
		name   string
		stdout string
		want   []zw.Candidate
	}{
		{
			name: "should parse local branch refs into branch candidates",
			stdout: `refs/heads/main
refs/heads/feature/login
`,
			want: []zw.Candidate{
				{
					Type:         zw.CandidateTypeLocalBranch,
					Display:      "main",
					Target:       "main",
					CollisionKey: "main",
					Terms: []zw.MatchTerm{
						{Value: "main", Source: zw.MatchTermSourceBranch},
					},
				},
				{
					Type:         zw.CandidateTypeLocalBranch,
					Display:      "feature/login",
					Target:       "feature/login",
					CollisionKey: "feature/login",
					Terms: []zw.MatchTerm{
						{Value: "feature/login", Source: zw.MatchTermSourceBranch},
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
			want: []zw.Candidate{
				{
					Type:         zw.CandidateTypeLocalBranch,
					Display:      "main",
					Target:       "main",
					CollisionKey: "main",
					Terms: []zw.MatchTerm{
						{Value: "main", Source: zw.MatchTermSourceBranch},
					},
				},
				{
					Type:         zw.CandidateTypeLocalBranch,
					Display:      "release/2026-02",
					Target:       "release/2026-02",
					CollisionKey: "release/2026-02",
					Terms: []zw.MatchTerm{
						{Value: "release/2026-02", Source: zw.MatchTermSourceBranch},
					},
				},
			},
		},
		{
			name: "should keep non-reference branch names as tolerant pass-through",
			stdout: `  main
  feature/login  
`,
			want: []zw.Candidate{
				{
					Type:         zw.CandidateTypeLocalBranch,
					Display:      "main",
					Target:       "main",
					CollisionKey: "main",
					Terms: []zw.MatchTerm{
						{Value: "main", Source: zw.MatchTermSourceBranch},
					},
				},
				{
					Type:         zw.CandidateTypeLocalBranch,
					Display:      "feature/login",
					Target:       "feature/login",
					CollisionKey: "feature/login",
					Terms: []zw.MatchTerm{
						{Value: "feature/login", Source: zw.MatchTermSourceBranch},
					},
				},
			},
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			runner := new(MockRunner)
			runner.On("Run", mock.Anything, []string{"for-each-ref", "--format=%(refname)", "refs/heads"}).Return(testCase.stdout, "", nil)

			gitClient, err := git.New(git.Deps{Runner: runner, Logger: logger.NewNoop()})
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

		gitClient, err := git.New(git.Deps{Runner: runner, Logger: logger.NewNoop()})
		require.NoError(t, err)

		got, err := gitClient.ListLocalBranches(t.Context())

		require.Error(t, err)
		assert.ErrorIs(t, err, runErr)
		assert.Nil(t, got)
		runner.AssertExpectations(t)
	})
}
