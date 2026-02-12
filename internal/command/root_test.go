package command_test

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/apzelos/zw"
	"github.com/apzelos/zw/internal/command"
	"github.com/apzelos/zw/internal/match"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_RootCommand(t *testing.T) {
	t.Run("should return constructor error when worktree lister dependency is missing", func(t *testing.T) {
		cmd, err := command.NewRootCommand(command.RootCommandDeps{Matcher: &stubMatcher{}})

		require.Error(t, err)
		assert.ErrorContains(t, err, "worktree lister is required")
		assert.Nil(t, cmd)
	})

	t.Run("should return constructor error when matcher dependency is missing", func(t *testing.T) {
		cmd, err := command.NewRootCommand(command.RootCommandDeps{WorktreeLister: &stubWorktreeLister{}})

		require.Error(t, err)
		assert.ErrorContains(t, err, "matcher is required")
		assert.Nil(t, cmd)
	})

	t.Run("should print matched worktree path when exact match is found after query normalization", func(t *testing.T) {
		cmd := mustNewRootCommand(t, command.RootCommandDeps{
			WorktreeLister: &stubWorktreeLister{
				candidates: []zw.Candidate{
					{
						Display: "main",
						Target:  "/Users/me/src/zw-main",
						Terms: []zw.MatchTerm{
							{Value: "main", Source: zw.MatchTermSourceBranch},
							{Value: "zw-main", Source: zw.MatchTermSourceDirectory},
						},
					},
					{
						Display: "My-Feature",
						Target:  "/Users/me/src/zw-my-feature",
						Terms: []zw.MatchTerm{
							{Value: "My-Feature", Source: zw.MatchTermSourceBranch},
							{Value: "zw-my-feature", Source: zw.MatchTermSourceDirectory},
						},
					},
				},
			},
			Matcher: match.NewExactMatcher(),
		})

		stdout, stderr, err := executeCommand(cmd, "  my-feature  ")

		require.NoError(t, err)
		assert.Equal(t, "/Users/me/src/zw-my-feature\n", stdout)
		assert.Empty(t, stderr)
	})

	t.Run("should print matched worktree path when query matches directory term", func(t *testing.T) {
		cmd := mustNewRootCommand(t, command.RootCommandDeps{
			WorktreeLister: &stubWorktreeLister{
				candidates: []zw.Candidate{
					{
						Display: "my-feature",
						Target:  "/Users/me/src/review",
						Terms: []zw.MatchTerm{
							{Value: "my-feature", Source: zw.MatchTermSourceBranch},
							{Value: "review", Source: zw.MatchTermSourceDirectory},
						},
					},
				},
			},
			Matcher: match.NewExactMatcher(),
		})

		stdout, stderr, err := executeCommand(cmd, "review")

		require.NoError(t, err)
		assert.Equal(t, "/Users/me/src/review\n", stdout)
		assert.Empty(t, stderr)
	})

	t.Run("should print help when query is missing", func(t *testing.T) {
		cmd := mustNewRootCommand(t, command.RootCommandDeps{
			WorktreeLister: &stubWorktreeLister{},
			Matcher:        &stubMatcher{},
		})

		stdout, stderr, err := executeCommand(cmd)

		require.NoError(t, err)
		assert.Contains(t, stdout, "Usage:")
		assert.Empty(t, stderr)
	})

	t.Run("should return error when normalized query is empty", func(t *testing.T) {
		cmd := mustNewRootCommand(t, command.RootCommandDeps{
			WorktreeLister: &stubWorktreeLister{},
			Matcher:        &stubMatcher{},
		})

		stdout, stderr, err := executeCommand(cmd, "   ")

		require.Error(t, err)
		assert.ErrorContains(t, err, "query cannot be empty")
		assert.Empty(t, stdout)
		assert.Empty(t, stderr)
	})

	t.Run("should return listing error when worktree listing fails", func(t *testing.T) {
		listingErr := errors.New("failed to list worktrees")
		cmd := mustNewRootCommand(t, command.RootCommandDeps{
			WorktreeLister: &stubWorktreeLister{err: listingErr},
			Matcher:        &stubMatcher{},
		})

		stdout, stderr, err := executeCommand(cmd, "my-feature")

		require.Error(t, err)
		assert.ErrorIs(t, err, listingErr)
		assert.Empty(t, stdout)
		assert.Empty(t, stderr)
	})

	t.Run("should return matcher error when exact matching fails", func(t *testing.T) {
		matchErr := errors.New("failed to match query")
		cmd := mustNewRootCommand(t, command.RootCommandDeps{
			WorktreeLister: &stubWorktreeLister{
				candidates: []zw.Candidate{{Display: "my-feature", Target: "/Users/me/src/zw-my-feature"}},
			},
			Matcher: &stubMatcher{err: matchErr},
		})

		stdout, stderr, err := executeCommand(cmd, "my-feature")

		require.Error(t, err)
		assert.ErrorIs(t, err, matchErr)
		assert.Empty(t, stdout)
		assert.Empty(t, stderr)
	})

	t.Run("should return clear error when exact match is not found", func(t *testing.T) {
		cmd := mustNewRootCommand(t, command.RootCommandDeps{
			WorktreeLister: &stubWorktreeLister{
				candidates: []zw.Candidate{{
					Display: "main",
					Target:  "/Users/me/src/zw-main",
					Terms: []zw.MatchTerm{
						{Value: "main", Source: zw.MatchTermSourceBranch},
					},
				}},
			},
			Matcher: match.NewExactMatcher(),
		})

		stdout, stderr, err := executeCommand(cmd, "my-feature")

		require.Error(t, err)
		assert.ErrorContains(t, err, `no worktree matches query "my-feature"`)
		assert.Empty(t, stdout)
		assert.Empty(t, stderr)
	})

	t.Run("should return clear error when multiple exact matches are found", func(t *testing.T) {
		cmd := mustNewRootCommand(t, command.RootCommandDeps{
			WorktreeLister: &stubWorktreeLister{
				candidates: []zw.Candidate{
					{
						Display: "my-feature",
						Target:  "/Users/me/src/zw-my-feature-a",
						Terms:   []zw.MatchTerm{{Value: "my-feature", Source: zw.MatchTermSourceBranch}},
					},
					{
						Display: "my-feature",
						Target:  "/Users/me/src/zw-my-feature-b",
						Terms:   []zw.MatchTerm{{Value: "my-feature", Source: zw.MatchTermSourceBranch}},
					},
				},
			},
			Matcher: match.NewExactMatcher(),
		})

		stdout, stderr, err := executeCommand(cmd, "my-feature")

		require.Error(t, err)
		assert.ErrorContains(t, err, `multiple worktrees match query "my-feature"`)
		assert.Empty(t, stdout)
		assert.Empty(t, stderr)
	})
}

func mustNewRootCommand(t *testing.T, deps command.RootCommandDeps) *cobra.Command {
	t.Helper()

	cmd, err := command.NewRootCommand(deps)
	require.NoError(t, err)

	return cmd
}

func executeCommand(cmd *cobra.Command, args ...string) (stdout string, stderr string, err error) {
	stdoutBuffer := bytes.Buffer{}
	stderrBuffer := bytes.Buffer{}

	cmd.SetOut(&stdoutBuffer)
	cmd.SetErr(&stderrBuffer)
	cmd.SetArgs(args)

	err = cmd.Execute()

	return stdoutBuffer.String(), stderrBuffer.String(), err
}

type stubWorktreeLister struct {
	candidates []zw.Candidate
	err        error
}

func (stub *stubWorktreeLister) ListWorktrees(_ context.Context) ([]zw.Candidate, error) {
	if stub.err != nil {
		return nil, stub.err
	}

	return stub.candidates, nil
}

type stubMatcher struct {
	matches []zw.Candidate
	err     error
}

func (stub *stubMatcher) Match(_ context.Context, _ []zw.Candidate, _ string) ([]zw.Candidate, error) {
	if stub.err != nil {
		return nil, stub.err
	}

	return stub.matches, nil
}
