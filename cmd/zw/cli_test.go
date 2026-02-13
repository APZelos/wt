package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_BuildCLI(t *testing.T) {
	t.Run("should register debug persistent flag on root command", func(t *testing.T) {
		cmd, err := buildCLI()

		require.NoError(t, err)

		debugFlag := cmd.PersistentFlags().Lookup(debugFlagName)
		require.NotNil(t, debugFlag)
		assert.Equal(t, "bool", debugFlag.Value.Type())
	})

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

	t.Run("should enable debug logging when --debug is provided", func(t *testing.T) {
		stateHome := t.TempDir()
		t.Setenv("XDG_STATE_HOME", stateHome)

		cmd, err := buildCLI()
		require.NoError(t, err)

		stdout, stderr, err := executeCommand(cmd, "--debug", "version")

		require.NoError(t, err)
		assert.Contains(t, stdout, "zw ")
		assert.Empty(t, stderr)

		debugLogPath := filepath.Join(stateHome, "zw", "debug.log")
		debugLogContent, err := os.ReadFile(debugLogPath)
		require.NoError(t, err)
		assert.Contains(t, string(debugLogContent), "printing version")
	})

	t.Run("should keep debug logging disabled when --debug=false is provided", func(t *testing.T) {
		stateHome := t.TempDir()
		t.Setenv("XDG_STATE_HOME", stateHome)

		cmd, err := buildCLI()
		require.NoError(t, err)

		stdout, stderr, err := executeCommand(cmd, "--debug=false", "version")

		require.NoError(t, err)
		assert.Contains(t, stdout, "zw ")
		assert.Empty(t, stderr)

		debugLogPath := filepath.Join(stateHome, "zw", "debug.log")
		_, err = os.Stat(debugLogPath)
		assert.ErrorIs(t, err, os.ErrNotExist)
	})
}
