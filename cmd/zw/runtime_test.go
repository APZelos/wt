package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/apzelos/zw/internal/config"
	"github.com/apzelos/zw/internal/logger"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Runtime_Logger(t *testing.T) {
	setIsolatedGlobalConfigHome(t)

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
	setIsolatedGlobalConfigHome(t)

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
		repositoryRoot := createRepository(t)
		writeLocalConfig(t, repositoryRoot, "[debug]\nenabled = true\n")

		nestedDirectory := filepath.Join(repositoryRoot, "nested", "deeper")
		require.NoError(t, os.MkdirAll(nestedDirectory, 0o755))
		setWorkingDirectory(t, nestedDirectory)

		runtimeConfig, err := NewRuntime().Config(newRuntimeConfigCommand(t))

		require.NoError(t, err)
		assert.True(t, runtimeConfig.Debug.Enabled)
	})

	t.Run("should load debug setting from global config file when local source is unavailable", func(t *testing.T) {
		outsideRepositoryDirectory := t.TempDir()
		setWorkingDirectory(t, outsideRepositoryDirectory)

		globalConfigHome := t.TempDir()
		t.Setenv(xdgConfigHomeEnvironmentName, globalConfigHome)
		writeGlobalConfig(t, globalConfigHome, "[debug]\nenabled = true\n")

		runtimeConfig, err := NewRuntime().Config(newRuntimeConfigCommand(t))

		require.NoError(t, err)
		assert.True(t, runtimeConfig.Debug.Enabled)
	})

	t.Run("should allow local config value to override global config value", func(t *testing.T) {
		repositoryRoot := createRepository(t)
		writeLocalConfig(t, repositoryRoot, "[debug]\nenabled = false\n")
		setWorkingDirectory(t, repositoryRoot)

		globalConfigHome := t.TempDir()
		t.Setenv(xdgConfigHomeEnvironmentName, globalConfigHome)
		writeGlobalConfig(t, globalConfigHome, "[debug]\nenabled = true\n")

		runtimeConfig, err := NewRuntime().Config(newRuntimeConfigCommand(t))

		require.NoError(t, err)
		assert.False(t, runtimeConfig.Debug.Enabled)
	})

	t.Run("should allow flag value to override global and local config values", func(t *testing.T) {
		repositoryRoot := createRepository(t)
		writeLocalConfig(t, repositoryRoot, "[debug]\nenabled = true\n")
		setWorkingDirectory(t, repositoryRoot)

		globalConfigHome := t.TempDir()
		t.Setenv(xdgConfigHomeEnvironmentName, globalConfigHome)
		writeGlobalConfig(t, globalConfigHome, "[debug]\nenabled = true\n")

		runtimeConfig, err := NewRuntime().Config(newRuntimeConfigCommand(t, "--debug=false"))

		require.NoError(t, err)
		assert.False(t, runtimeConfig.Debug.Enabled)
	})

	t.Run("should load global config from HOME when XDG config home is not set", func(t *testing.T) {
		outsideRepositoryDirectory := t.TempDir()
		setWorkingDirectory(t, outsideRepositoryDirectory)

		t.Setenv(xdgConfigHomeEnvironmentName, "")
		homeDirectory := t.TempDir()
		t.Setenv(homeEnvironmentName, homeDirectory)

		homeGlobalConfigPath := filepath.Join(homeDirectory, homeConfigDirectoryName, globalConfigDirectoryName, globalConfigFileName)
		require.NoError(t, os.MkdirAll(filepath.Dir(homeGlobalConfigPath), 0o755))
		require.NoError(t, os.WriteFile(homeGlobalConfigPath, []byte("[debug]\nenabled = true\n"), 0o644))

		runtimeConfig, err := NewRuntime().Config(newRuntimeConfigCommand(t))

		require.NoError(t, err)
		assert.True(t, runtimeConfig.Debug.Enabled)
	})

	t.Run("should skip global config source when both config home and home are unset", func(t *testing.T) {
		outsideRepositoryDirectory := t.TempDir()
		setWorkingDirectory(t, outsideRepositoryDirectory)

		t.Setenv(xdgConfigHomeEnvironmentName, "")
		t.Setenv(homeEnvironmentName, "")

		runtimeConfig, err := NewRuntime().Config(newRuntimeConfigCommand(t))

		require.NoError(t, err)
		assert.False(t, runtimeConfig.Debug.Enabled)
	})

	t.Run("should allow flag value to override local config file", func(t *testing.T) {
		repositoryRoot := createRepository(t)
		writeLocalConfig(t, repositoryRoot, "[debug]\nenabled = true\n")
		setWorkingDirectory(t, repositoryRoot)

		runtimeConfig, err := NewRuntime().Config(newRuntimeConfigCommand(t, "--debug=false"))

		require.NoError(t, err)
		assert.False(t, runtimeConfig.Debug.Enabled)
	})

	t.Run("should return error with path when local config file is malformed", func(t *testing.T) {
		repositoryRoot := createRepository(t)
		localConfigPath := filepath.Join(repositoryRoot, localConfigFileName)
		require.NoError(t, os.WriteFile(localConfigPath, []byte("[debug]\nenabled = \"yes\"\n"), 0o644))
		setWorkingDirectory(t, repositoryRoot)

		_, err := NewRuntime().Config(newRuntimeConfigCommand(t))

		require.Error(t, err)
		assert.ErrorContains(t, err, localConfigPath)
	})

	t.Run("should return error with path when global config file is malformed", func(t *testing.T) {
		outsideRepositoryDirectory := t.TempDir()
		setWorkingDirectory(t, outsideRepositoryDirectory)

		globalConfigHome := t.TempDir()
		t.Setenv(xdgConfigHomeEnvironmentName, globalConfigHome)
		globalConfigPath := writeGlobalConfig(t, globalConfigHome, "[debug]\nenabled = \"yes\"\n")

		_, err := NewRuntime().Config(newRuntimeConfigCommand(t))

		require.Error(t, err)
		assert.ErrorContains(t, err, globalConfigPath)
	})

	t.Run("should skip local config source when command runs outside repository", func(t *testing.T) {
		outsideRepositoryDirectory := t.TempDir()
		setWorkingDirectory(t, outsideRepositoryDirectory)

		runtimeConfig, err := NewRuntime().Config(newRuntimeConfigCommand(t))

		require.NoError(t, err)
		assert.False(t, runtimeConfig.Debug.Enabled)
	})

	t.Run("should discover worktree root when linked worktree .git marker is a file", func(t *testing.T) {
		_, linkedWorktreeDirectory := createLinkedWorktreeLayout(t)
		writeLocalConfig(t, linkedWorktreeDirectory, "[debug]\nenabled = true\n")

		nestedDirectory := filepath.Join(linkedWorktreeDirectory, "nested")
		require.NoError(t, os.MkdirAll(nestedDirectory, 0o755))
		setWorkingDirectory(t, nestedDirectory)

		runtimeConfig, err := NewRuntime().Config(newRuntimeConfigCommand(t))

		require.NoError(t, err)
		assert.True(t, runtimeConfig.Debug.Enabled)
	})

	t.Run("should load local config from primary worktree when linked worktree config is unavailable", func(t *testing.T) {
		primaryWorktreeDirectory, linkedWorktreeDirectory := createLinkedWorktreeLayout(t)
		writeLocalConfig(t, primaryWorktreeDirectory, "[debug]\nenabled = true\n")
		setWorkingDirectory(t, linkedWorktreeDirectory)

		runtimeConfig, err := NewRuntime().Config(newRuntimeConfigCommand(t))

		require.NoError(t, err)
		assert.True(t, runtimeConfig.Debug.Enabled)
	})

	t.Run("should prioritize linked worktree local config over primary worktree local config", func(t *testing.T) {
		primaryWorktreeDirectory, linkedWorktreeDirectory := createLinkedWorktreeLayout(t)
		writeLocalConfig(t, primaryWorktreeDirectory, "[debug]\nenabled = false\n")
		writeLocalConfig(t, linkedWorktreeDirectory, "[debug]\nenabled = true\n")
		setWorkingDirectory(t, linkedWorktreeDirectory)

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

func createRepository(t *testing.T) string {
	t.Helper()

	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git executable is required for repository tests")
	}

	repositoryRoot := t.TempDir()
	runGitCommand(t, repositoryRoot, "init")

	return repositoryRoot
}

func createLinkedWorktreeLayout(t *testing.T) (string, string) {
	t.Helper()

	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git executable is required for linked worktree tests")
	}

	workspaceDirectory := filepath.Join(t.TempDir(), "console")
	primaryWorktreeDirectory := filepath.Join(workspaceDirectory, "main")
	linkedWorktreeDirectory := filepath.Join(workspaceDirectory, "review")

	require.NoError(t, os.MkdirAll(workspaceDirectory, 0o755))
	runGitCommand(t, workspaceDirectory, "init", "main")
	runGitCommand(t, primaryWorktreeDirectory, "-c", "user.name=Runtime Test", "-c", "user.email=runtime-test@example.com", "commit", "--allow-empty", "-m", "init")
	runGitCommand(t, primaryWorktreeDirectory, "worktree", "add", linkedWorktreeDirectory)

	return primaryWorktreeDirectory, linkedWorktreeDirectory
}

func runGitCommand(t *testing.T, directory string, arguments ...string) {
	t.Helper()

	command := exec.Command("git", arguments...)
	command.Dir = directory

	output, err := command.CombinedOutput()
	require.NoErrorf(t, err, "git command failed in %q with args %v: %s", directory, arguments, string(output))
}

func writeLocalConfig(t *testing.T, repositoryRoot string, content string) {
	t.Helper()

	path := filepath.Join(repositoryRoot, localConfigFileName)
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
}

func writeGlobalConfig(t *testing.T, configHome string, content string) string {
	t.Helper()

	path := filepath.Join(configHome, globalConfigDirectoryName, globalConfigFileName)
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))

	return path
}

func setIsolatedGlobalConfigHome(t *testing.T) {
	t.Helper()

	t.Setenv(xdgConfigHomeEnvironmentName, t.TempDir())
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
