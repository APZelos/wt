package main

import (
	"errors"
	"fmt"
	"testing"

	"github.com/apzelos/zw/internal/command"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_VersionCommand(t *testing.T) {
	t.Run("should return constructor error when version handler dependency is missing", func(t *testing.T) {
		cmd, err := newVersionCommand(nil)

		require.Error(t, err)
		assert.ErrorIs(t, err, ErrVersionHandlerRequired)
		assert.Nil(t, cmd)
	})

	t.Run("should return handler error when runtime resolution fails", func(t *testing.T) {
		resolveErr := errors.New("failed to resolve runtime")
		cmd := mustNewVersionCommand(t, func(*cobra.Command) error {
			return resolveErr
		})

		stdout, stderr, err := executeCommand(cmd)

		require.Error(t, err)
		assert.ErrorIs(t, err, resolveErr)
		assert.Empty(t, stdout)
		assert.Empty(t, stderr)
	})

	t.Run("should map handler output to stdout", func(t *testing.T) {
		cmd := mustNewVersionCommand(t, func(cmd *cobra.Command) error {
			_, err := cmd.OutOrStdout().Write([]byte("zw " + command.Version + "\n"))
			if err != nil {
				return fmt.Errorf("write version output: %w", err)
			}

			return nil
		})

		stdout, stderr, err := executeCommand(cmd)

		require.NoError(t, err)
		assert.Equal(t, "zw "+command.Version+"\n", stdout)
		assert.Empty(t, stderr)
	})

	t.Run("should return handler error when version output fails", func(t *testing.T) {
		handleErr := errors.New("write failed")
		cmd := mustNewVersionCommand(t, func(*cobra.Command) error {
			return handleErr
		})

		stdout, stderr, err := executeCommand(cmd)

		require.Error(t, err)
		assert.ErrorIs(t, err, handleErr)
		assert.Empty(t, stdout)
		assert.Empty(t, stderr)
	})
}

func mustNewVersionCommand(t *testing.T, handle versionCommandHandler) *cobra.Command {
	t.Helper()

	cmd, err := newVersionCommand(handle)
	require.NoError(t, err)

	return cmd
}
