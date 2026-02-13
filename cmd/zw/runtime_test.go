package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/apzelos/zw/internal/config"
	"github.com/apzelos/zw/internal/logger"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Runtime_Logger(t *testing.T) {
	t.Run("should return noop logger when debug is disabled", func(t *testing.T) {
		setWorkingDirectory(t, t.TempDir())

		debugEnabled := false
		rt := newTestRuntime(config.LayerConfig{
			Debug: config.DebugLayerConfig{Enabled: &debugEnabled},
		})

		runtimeLogger, err := rt.Logger(&cobra.Command{})

		require.NoError(t, err)
		assert.IsType(t, &logger.NoopLogger{}, runtimeLogger)
	})

	t.Run("should return file logger when debug is enabled", func(t *testing.T) {
		setWorkingDirectory(t, t.TempDir())

		stateHome := t.TempDir()
		t.Setenv("XDG_STATE_HOME", stateHome)

		debugEnabled := true
		rt := newTestRuntime(config.LayerConfig{
			Debug: config.DebugLayerConfig{Enabled: &debugEnabled},
		})

		runtimeLogger, err := rt.Logger(&cobra.Command{})

		require.NoError(t, err)

		runtimeLogger.Debug("debug log from runtime resolver")

		debugLogPath := filepath.Join(stateHome, "zw", "debug.log")
		debugLogFileContent, err := os.ReadFile(debugLogPath)
		require.NoError(t, err)
		assert.Contains(t, string(debugLogFileContent), "zw session")
		assert.Contains(t, string(debugLogFileContent), "debug log from runtime resolver")
	})

	t.Run("should return error when debug logger setup fails", func(t *testing.T) {
		setWorkingDirectory(t, t.TempDir())

		t.Setenv("XDG_STATE_HOME", "")
		t.Setenv("HOME", "")

		debugEnabled := true
		rt := newTestRuntime(config.LayerConfig{
			Debug: config.DebugLayerConfig{Enabled: &debugEnabled},
		})

		runtimeLogger, err := rt.Logger(&cobra.Command{})

		require.Error(t, err)
		assert.ErrorContains(t, err, "build runtime logger")
		assert.Nil(t, runtimeLogger)
	})
}

func Test_Runtime_Config(t *testing.T) {
	t.Run("should apply last layer value when debug flag is not provided", func(t *testing.T) {
		setWorkingDirectory(t, t.TempDir())

		debugEnabledLowPriority := false
		debugEnabledHighPriority := true

		rt := newTestRuntime(
			config.LayerConfig{Debug: config.DebugLayerConfig{Enabled: &debugEnabledLowPriority}},
			config.LayerConfig{Debug: config.DebugLayerConfig{Enabled: &debugEnabledHighPriority}},
		)

		runtimeConfig, err := rt.Config(newRuntimeConfigCommand(t))

		require.NoError(t, err)
		assert.True(t, runtimeConfig.Debug.Enabled)
	})

	t.Run("should enable debug when --debug is provided", func(t *testing.T) {
		setWorkingDirectory(t, t.TempDir())

		rt := newTestRuntime(config.DefaultLayerConfig())

		runtimeConfig, err := rt.Config(newRuntimeConfigCommand(t, "--debug"))

		require.NoError(t, err)
		assert.True(t, runtimeConfig.Debug.Enabled)
	})

	t.Run("should disable debug when --debug=false overrides lower layer", func(t *testing.T) {
		setWorkingDirectory(t, t.TempDir())

		debugEnabled := true
		rt := newTestRuntime(config.LayerConfig{
			Debug: config.DebugLayerConfig{Enabled: &debugEnabled},
		})

		runtimeConfig, err := rt.Config(newRuntimeConfigCommand(t, "--debug=false"))

		require.NoError(t, err)
		assert.False(t, runtimeConfig.Debug.Enabled)
	})

	t.Run("should keep lower layer value when debug flag is omitted", func(t *testing.T) {
		setWorkingDirectory(t, t.TempDir())

		debugEnabled := true
		rt := newTestRuntime(config.LayerConfig{
			Debug: config.DebugLayerConfig{Enabled: &debugEnabled},
		})

		runtimeConfig, err := rt.Config(newRuntimeConfigCommand(t))

		require.NoError(t, err)
		assert.True(t, runtimeConfig.Debug.Enabled)
	})

	t.Run("should load debug setting from local config file in repository root", func(t *testing.T) {
		repositoryRoot := createRepository(t, false)
		writeLocalConfig(t, repositoryRoot, "[debug]\nenabled = true\n")

		nestedDirectory := filepath.Join(repositoryRoot, "nested", "deeper")
		require.NoError(t, os.MkdirAll(nestedDirectory, 0o755))
		setWorkingDirectory(t, nestedDirectory)

		runtimeConfig, err := NewRuntime().Config(newRuntimeConfigCommand(t))

		require.NoError(t, err)
		assert.True(t, runtimeConfig.Debug.Enabled)
	})

	t.Run("should allow flag value to override local config file", func(t *testing.T) {
		repositoryRoot := createRepository(t, false)
		writeLocalConfig(t, repositoryRoot, "[debug]\nenabled = true\n")
		setWorkingDirectory(t, repositoryRoot)

		runtimeConfig, err := NewRuntime().Config(newRuntimeConfigCommand(t, "--debug=false"))

		require.NoError(t, err)
		assert.False(t, runtimeConfig.Debug.Enabled)
	})

	t.Run("should return error with path when local config file is malformed", func(t *testing.T) {
		repositoryRoot := createRepository(t, false)
		localConfigPath := filepath.Join(repositoryRoot, localConfigFileName)
		require.NoError(t, os.WriteFile(localConfigPath, []byte("[debug]\nenabled = \"yes\"\n"), 0o644))
		setWorkingDirectory(t, repositoryRoot)

		_, err := NewRuntime().Config(newRuntimeConfigCommand(t))

		require.Error(t, err)
		assert.ErrorContains(t, err, localConfigPath)
	})

	t.Run("should skip local config source when command runs outside repository", func(t *testing.T) {
		outsideRepositoryDirectory := t.TempDir()
		setWorkingDirectory(t, outsideRepositoryDirectory)

		runtimeConfig, err := NewRuntime().Config(newRuntimeConfigCommand(t))

		require.NoError(t, err)
		assert.False(t, runtimeConfig.Debug.Enabled)
	})

	t.Run("should discover repository root when .git marker is a file", func(t *testing.T) {
		repositoryRoot := createRepository(t, true)
		writeLocalConfig(t, repositoryRoot, "[debug]\nenabled = true\n")

		nestedDirectory := filepath.Join(repositoryRoot, "nested")
		require.NoError(t, os.MkdirAll(nestedDirectory, 0o755))
		setWorkingDirectory(t, nestedDirectory)

		runtimeConfig, err := NewRuntime().Config(newRuntimeConfigCommand(t))

		require.NoError(t, err)
		assert.True(t, runtimeConfig.Debug.Enabled)
	})
}

func newRuntimeConfigCommand(t *testing.T, args ...string) *cobra.Command {
	t.Helper()

	cmd := &cobra.Command{Use: "zw"}
	cmd.Flags().Bool(debugFlagName, false, "Enable debug logging")

	err := cmd.Flags().Parse(args)
	require.NoError(t, err)

	return cmd
}

func newTestRuntime(layers ...config.LayerConfig) *Runtime {
	resolvedLayers := append([]config.LayerConfig(nil), layers...)

	return &Runtime{layers: resolvedLayers}
}

func createRepository(t *testing.T, gitMarkerAsFile bool) string {
	t.Helper()

	repositoryRoot := t.TempDir()
	gitMarkerPath := filepath.Join(repositoryRoot, gitMetadataName)

	if gitMarkerAsFile {
		require.NoError(t, os.WriteFile(gitMarkerPath, []byte("gitdir: /tmp/non-existent\n"), 0o644))
		return repositoryRoot
	}

	require.NoError(t, os.Mkdir(gitMarkerPath, 0o755))

	return repositoryRoot
}

func writeLocalConfig(t *testing.T, repositoryRoot string, content string) {
	t.Helper()

	path := filepath.Join(repositoryRoot, localConfigFileName)
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
}

func setWorkingDirectory(t *testing.T, directory string) {
	t.Helper()

	originalDirectory, err := os.Getwd()
	require.NoError(t, err)

	require.NoError(t, os.Chdir(directory))
	t.Cleanup(func() {
		require.NoError(t, os.Chdir(originalDirectory))
	})
}
