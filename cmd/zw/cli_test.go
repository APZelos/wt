package main

import (
	"bytes"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_BuildCLI(t *testing.T) {
	t.Run("should include init and version subcommands when cli is built", func(t *testing.T) {
		cmd, err := buildCLI()

		require.NoError(t, err)

		initCommand, _, err := cmd.Find([]string{"init"})
		require.NoError(t, err)
		require.NotNil(t, initCommand)
		assert.Equal(t, "init", initCommand.Name())

		versionCommand, _, err := cmd.Find([]string{"version"})
		require.NoError(t, err)
		require.NotNil(t, versionCommand)
		assert.Equal(t, "version", versionCommand.Name())
	})

	t.Run("should execute version subcommand when cli is built", func(t *testing.T) {
		cmd, err := buildCLI()

		require.NoError(t, err)

		stdout, stderr, err := executeCommand(cmd, "version")

		require.NoError(t, err)
		assert.Contains(t, stdout, "zw ")
		assert.Empty(t, stderr)
	})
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
