package command

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_InitCommand(t *testing.T) {
	t.Run("should print script to stdout for zw init zsh", func(t *testing.T) {
		stdout, stderr, err := executeRootCommand("init", "zsh")

		require.NoError(t, err)
		assert.Contains(t, stdout, "zw() {")
		assert.Contains(t, stdout, "command zw \"$@\"")
		assert.Empty(t, stderr)
	})

	t.Run("should normalize shell input before rendering script", func(t *testing.T) {
		stdout, stderr, err := executeRootCommand("init", "  ZSH  ")

		require.NoError(t, err)
		assert.Contains(t, stdout, "zw() {")
		assert.Contains(t, stdout, "command zw \"$@\"")
		assert.Empty(t, stderr)
	})

	t.Run("should return usage error when shell arg is missing", func(t *testing.T) {
		stdout, _, err := executeRootCommand("init")

		require.Error(t, err)
		assert.ErrorContains(t, err, "missing shell argument")
		assert.ErrorContains(t, err, "supported: zsh")
		assert.Empty(t, stdout)
	})

	t.Run("should return usage error when extra args are provided", func(t *testing.T) {
		stdout, _, err := executeRootCommand("init", "zsh", "extra")

		require.Error(t, err)
		assert.ErrorContains(t, err, "accepts 1 arg(s)")
		assert.ErrorContains(t, err, "received 2")
		assert.Empty(t, stdout)
	})

	t.Run("should return clear unsupported shell error for unknown shell", func(t *testing.T) {
		stdout, _, err := executeRootCommand("init", "fish")

		require.Error(t, err)
		assert.ErrorContains(t, err, `unsupported shell "fish" (supported: zsh)`)
		assert.Empty(t, stdout)
	})
}

func executeRootCommand(args ...string) (stdout string, stderr string, err error) {
	stdoutBuffer := bytes.Buffer{}
	stderrBuffer := bytes.Buffer{}

	root.SetOut(&stdoutBuffer)
	root.SetErr(&stderrBuffer)
	root.SetArgs(args)

	err = root.Execute()

	return stdoutBuffer.String(), stderrBuffer.String(), err
}
