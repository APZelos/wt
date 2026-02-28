package main

import (
	"errors"
	"fmt"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_ConfigCommand(t *testing.T) {
	t.Run("should return constructor error when config handler dependency is missing", func(t *testing.T) {
		cmd, err := newConfigCommand(nil)

		require.Error(t, err)
		assert.ErrorIs(t, err, ErrConfigHandlerRequired)
		assert.Nil(t, cmd)
	})

	t.Run("should return handler error when runtime resolution fails", func(t *testing.T) {
		resolveErr := errors.New("failed to resolve runtime")
		cmd := mustNewConfigCommand(t, func(*cobra.Command) error {
			return resolveErr
		})

		stdout, stderr, err := executeCommand(cmd)

		require.Error(t, err)
		assert.ErrorIs(t, err, resolveErr)
		assert.Empty(t, stdout)
		assert.Empty(t, stderr)
	})

	t.Run("should map handler output to stdout", func(t *testing.T) {
		cmd := mustNewConfigCommand(t, func(cmd *cobra.Command) error {
			_, err := cmd.OutOrStdout().Write([]byte("[debug]\nenabled = false\n"))
			if err != nil {
				return fmt.Errorf("write config output: %w", err)
			}

			return nil
		})

		stdout, stderr, err := executeCommand(cmd)

		require.NoError(t, err)
		assert.Equal(t, "[debug]\nenabled = false\n", stdout)
		assert.Empty(t, stderr)
	})

	t.Run("should return handler error when config output fails", func(t *testing.T) {
		handleErr := errors.New("write failed")
		cmd := mustNewConfigCommand(t, func(*cobra.Command) error {
			return handleErr
		})

		stdout, stderr, err := executeCommand(cmd)

		require.Error(t, err)
		assert.ErrorIs(t, err, handleErr)
		assert.Empty(t, stdout)
		assert.Empty(t, stderr)
	})

	t.Run("should map command parsing errors when extra args are provided", func(t *testing.T) {
		called := false
		cmd := mustNewConfigCommand(t, func(*cobra.Command) error {
			called = true
			return nil
		})

		stdout, stderr, err := executeCommand(cmd, "extra")

		require.Error(t, err)
		assert.ErrorContains(t, err, "unknown command \"extra\" for \"config\"")
		assert.Empty(t, stdout)
		assert.Empty(t, stderr)
		assert.False(t, called)
	})
}

func mustNewConfigCommand(t *testing.T, handle configCommandHandler) *cobra.Command {
	t.Helper()

	cmd, err := newConfigCommand(handle)
	require.NoError(t, err)

	return cmd
}
