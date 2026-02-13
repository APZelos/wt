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
		debugEnabled := false
		rt := newTestRuntime(config.LayerConfig{
			Debug: config.DebugLayerConfig{Enabled: &debugEnabled},
		})

		runtimeLogger, err := rt.Logger(&cobra.Command{})

		require.NoError(t, err)
		assert.IsType(t, &logger.NoopLogger{}, runtimeLogger)
	})

	t.Run("should return file logger when debug is enabled", func(t *testing.T) {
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
		debugEnabledLowPriority := false
		debugEnabledHighPriority := true

		rt := newTestRuntime(
			config.LayerConfig{Debug: config.DebugLayerConfig{Enabled: &debugEnabledLowPriority}},
			config.LayerConfig{Debug: config.DebugLayerConfig{Enabled: &debugEnabledHighPriority}},
		)

		runtimeConfig := rt.Config(newRuntimeConfigCommand(t))

		assert.True(t, runtimeConfig.Debug.Enabled)
	})

	t.Run("should enable debug when --debug is provided", func(t *testing.T) {
		rt := newTestRuntime(config.DefaultLayerConfig())

		runtimeConfig := rt.Config(newRuntimeConfigCommand(t, "--debug"))

		assert.True(t, runtimeConfig.Debug.Enabled)
	})

	t.Run("should disable debug when --debug=false overrides lower layer", func(t *testing.T) {
		debugEnabled := true
		rt := newTestRuntime(config.LayerConfig{
			Debug: config.DebugLayerConfig{Enabled: &debugEnabled},
		})

		runtimeConfig := rt.Config(newRuntimeConfigCommand(t, "--debug=false"))

		assert.False(t, runtimeConfig.Debug.Enabled)
	})

	t.Run("should keep lower layer value when debug flag is omitted", func(t *testing.T) {
		debugEnabled := true
		rt := newTestRuntime(config.LayerConfig{
			Debug: config.DebugLayerConfig{Enabled: &debugEnabled},
		})

		runtimeConfig := rt.Config(newRuntimeConfigCommand(t))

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
