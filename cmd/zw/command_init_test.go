package main

import (
	"errors"
	"fmt"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_InitCommand(t *testing.T) {
	t.Run("should return constructor error when init handler dependency is missing", func(t *testing.T) {
		cmd, err := newInitCommand(nil)

		require.Error(t, err)
		assert.ErrorIs(t, err, ErrInitHandlerRequired)
		assert.Nil(t, cmd)
	})

	t.Run("should return handler error when runtime resolution fails", func(t *testing.T) {
		resolveErr := errors.New("failed to resolve runtime")
		cmd := mustNewInitCommand(t, func(*cobra.Command, string) error {
			return resolveErr
		})

		stdout, stderr, err := executeCommand(cmd, "zsh")

		require.Error(t, err)
		assert.ErrorIs(t, err, resolveErr)
		assert.Empty(t, stdout)
		assert.Empty(t, stderr)
	})

	t.Run("should map handler output to stdout for valid shell argument", func(t *testing.T) {
		cmd := mustNewInitCommand(t, func(cmd *cobra.Command, _ string) error {
			_, err := cmd.OutOrStdout().Write([]byte("zw() {\n  command zw \"$@\"\n}\n"))
			if err != nil {
				return fmt.Errorf("write init output: %w", err)
			}

			return nil
		})

		stdout, stderr, err := executeCommand(cmd, "zsh")

		require.NoError(t, err)
		assert.Contains(t, stdout, "zw() {")
		assert.Contains(t, stdout, "command zw \"$@\"")
		assert.Empty(t, stderr)
	})

	t.Run("should return handler error when init script rendering fails", func(t *testing.T) {
		handleErr := errors.New("unsupported shell")
		cmd := mustNewInitCommand(t, func(*cobra.Command, string) error {
			return handleErr
		})

		stdout, stderr, err := executeCommand(cmd, "fish")

		require.Error(t, err)
		assert.ErrorIs(t, err, handleErr)
		assert.Empty(t, stdout)
		assert.Empty(t, stderr)
	})

	t.Run("should map argument validation errors when shell arg is missing", func(t *testing.T) {
		called := false
		cmd := mustNewInitCommand(t, func(*cobra.Command, string) error {
			called = true
			return nil
		})

		stdout, stderr, err := executeCommand(cmd)

		require.Error(t, err)
		assert.ErrorIs(t, err, ErrInitShellArgumentRequired)
		assert.ErrorContains(t, err, "supported: zsh")
		assert.Empty(t, stdout)
		assert.Empty(t, stderr)
		assert.False(t, called)
	})

	t.Run("should map argument validation errors when extra args are provided", func(t *testing.T) {
		called := false
		cmd := mustNewInitCommand(t, func(*cobra.Command, string) error {
			called = true
			return nil
		})

		stdout, stderr, err := executeCommand(cmd, "zsh", "extra")

		require.Error(t, err)
		assert.ErrorIs(t, err, ErrInitTooManyArguments)
		assert.ErrorContains(t, err, "received 2")
		assert.Empty(t, stdout)
		assert.Empty(t, stderr)
		assert.False(t, called)
	})
}

func mustNewInitCommand(t *testing.T, handle initCommandHandler) *cobra.Command {
	t.Helper()

	cmd, err := newInitCommand(handle)
	require.NoError(t, err)

	return cmd
}
