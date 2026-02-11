package command_test

import (
	"testing"

	"github.com/apzelos/zw/internal/command"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_InitCommand(t *testing.T) {
	t.Run("should print script to stdout for zw init zsh", func(t *testing.T) {
		stdout, stderr, err := executeCommand(command.NewRootCommand(), "init", "zsh")

		require.NoError(t, err)
		assert.Contains(t, stdout, "zw() {")
		assert.Contains(t, stdout, "command zw \"$@\"")
		assert.Empty(t, stderr)
	})

	t.Run("should normalize shell input before rendering script", func(t *testing.T) {
		stdout, stderr, err := executeCommand(command.NewRootCommand(), "init", "  ZSH  ")

		require.NoError(t, err)
		assert.Contains(t, stdout, "zw() {")
		assert.Contains(t, stdout, "command zw \"$@\"")
		assert.Empty(t, stderr)
	})

	t.Run("should return usage error when shell arg is missing", func(t *testing.T) {
		stdout, _, err := executeCommand(command.NewRootCommand(), "init")

		require.Error(t, err)
		assert.ErrorContains(t, err, "missing shell argument")
		assert.ErrorContains(t, err, "supported: zsh")
		assert.Empty(t, stdout)
	})

	t.Run("should return usage error when extra args are provided", func(t *testing.T) {
		stdout, _, err := executeCommand(command.NewRootCommand(), "init", "zsh", "extra")

		require.Error(t, err)
		assert.ErrorContains(t, err, "accepts 1 arg(s)")
		assert.ErrorContains(t, err, "received 2")
		assert.Empty(t, stdout)
	})

	t.Run("should return clear unsupported shell error for unknown shell", func(t *testing.T) {
		stdout, _, err := executeCommand(command.NewRootCommand(), "init", "fish")

		require.Error(t, err)
		assert.ErrorContains(t, err, `unsupported shell "fish" (supported: zsh)`)
		assert.Empty(t, stdout)
	})
}
