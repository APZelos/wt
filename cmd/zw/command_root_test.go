package main

import (
	"context"
	"errors"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_RootCommand(t *testing.T) {
	t.Run("should return constructor error when root handler dependency is missing", func(t *testing.T) {
		cmd, err := newRootCommand(nil)

		require.Error(t, err)
		assert.ErrorContains(t, err, "root handler is required")
		assert.Nil(t, cmd)
	})

	t.Run("should return handler error when runtime resolution fails", func(t *testing.T) {
		resolveErr := errors.New("failed to resolve runtime")
		cmd := mustNewRootCommand(t, func(context.Context, *cobra.Command, string) (string, error) {
			return "", resolveErr
		})

		stdout, stderr, err := executeCommand(cmd, "my-feature")

		require.Error(t, err)
		assert.ErrorIs(t, err, resolveErr)
		assert.Empty(t, stdout)
		assert.Empty(t, stderr)
	})

	t.Run("should return handler error when query handling fails", func(t *testing.T) {
		handleErr := errors.New("no worktree match")
		cmd := mustNewRootCommand(t, func(context.Context, *cobra.Command, string) (string, error) {
			return "", handleErr
		})

		stdout, stderr, err := executeCommand(cmd, "my-feature")

		require.Error(t, err)
		assert.ErrorIs(t, err, handleErr)
		assert.Empty(t, stdout)
		assert.Empty(t, stderr)
	})

	t.Run("should print help when query is missing", func(t *testing.T) {
		called := false
		cmd := mustNewRootCommand(t, func(context.Context, *cobra.Command, string) (string, error) {
			called = true
			return "", nil
		})

		stdout, stderr, err := executeCommand(cmd)

		require.NoError(t, err)
		assert.Contains(t, stdout, "Usage:")
		assert.Contains(t, stdout, "zw -- version")
		assert.Contains(t, stdout, "zw -- config")
		assert.Empty(t, stderr)
		assert.False(t, called)
	})

	t.Run("should forward query input when argument separator is used", func(t *testing.T) {
		capturedQuery := ""
		cmd := mustNewRootCommand(t, func(_ context.Context, _ *cobra.Command, queryInput string) (string, error) {
			capturedQuery = queryInput
			return "/Users/me/src/zw-main", nil
		})

		stdout, stderr, err := executeCommand(cmd, "--", "version")

		require.NoError(t, err)
		assert.Equal(t, "/Users/me/src/zw-main\n", stdout)
		assert.Empty(t, stderr)
		assert.Equal(t, "version", capturedQuery)
	})

	t.Run("should map handler output to stdout when query resolves to a target", func(t *testing.T) {
		cmd := mustNewRootCommand(t, func(context.Context, *cobra.Command, string) (string, error) {
			return "/Users/me/src/zw-my-feature", nil
		})

		stdout, stderr, err := executeCommand(cmd, "my-feature")

		require.NoError(t, err)
		assert.Equal(t, "/Users/me/src/zw-my-feature\n", stdout)
		assert.Empty(t, stderr)
	})

	t.Run("should map Cobra maximum-arg validation errors", func(t *testing.T) {
		called := false
		cmd := mustNewRootCommand(t, func(context.Context, *cobra.Command, string) (string, error) {
			called = true
			return "", nil
		})

		stdout, stderr, err := executeCommand(cmd, "one", "two")

		require.Error(t, err)
		assert.ErrorContains(t, err, "accepts at most 1 arg(s), received 2")
		assert.Empty(t, stdout)
		assert.Empty(t, stderr)
		assert.False(t, called)
	})
}

func mustNewRootCommand(t *testing.T, handle rootCommandHandler) *cobra.Command {
	t.Helper()

	cmd, err := newRootCommand(handle)
	require.NoError(t, err)

	return cmd
}
