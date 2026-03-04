package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/apzelos/wt"
	"github.com/apzelos/wt/internal/config"
	"github.com/apzelos/wt/internal/logger"
	"github.com/apzelos/wt/internal/match"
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

		debugLogPath := filepath.Join(stateHome, "wt", "debug.log")
		debugLogFileContent, err := os.ReadFile(debugLogPath)
		require.NoError(t, err)
		assert.Contains(t, string(debugLogFileContent), "wt session")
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

func Test_buildRuntimeMatcher(t *testing.T) {
	t.Run("should build exact matcher when strategy is exact", func(t *testing.T) {
		runtimeMatcher, err := buildRuntimeMatcher(
			config.RuntimeConfig{Match: config.MatchConfig{Strategy: config.MatchStrategyExact}},
			logger.NewNoop(),
		)

		require.NoError(t, err)
		assert.IsType(t, &match.ExactMatcher{}, runtimeMatcher)
	})

	t.Run("should build fuzzy matcher when strategy is fuzzy", func(t *testing.T) {
		runtimeMatcher, err := buildRuntimeMatcher(
			config.RuntimeConfig{Match: config.MatchConfig{Strategy: config.MatchStrategyFuzzy}},
			logger.NewNoop(),
		)

		require.NoError(t, err)
		assert.IsType(t, &match.FuzzyMatcher{}, runtimeMatcher)
	})

	t.Run("should build hybrid matcher when strategy is hybrid", func(t *testing.T) {
		runtimeMatcher, err := buildRuntimeMatcher(
			config.RuntimeConfig{Match: config.MatchConfig{Strategy: config.MatchStrategyHybrid}},
			logger.NewNoop(),
		)

		require.NoError(t, err)
		assert.IsType(t, &match.HybridMatcher{}, runtimeMatcher)
	})

	t.Run("should return error when exact matcher dependencies are invalid", func(t *testing.T) {
		runtimeMatcher, err := buildRuntimeMatcher(
			config.RuntimeConfig{Match: config.MatchConfig{Strategy: config.MatchStrategyExact}},
			nil,
		)

		require.Error(t, err)
		assert.ErrorContains(t, err, "create exact matcher")
		assert.Nil(t, runtimeMatcher)
	})

	t.Run("should return error when fuzzy matcher dependencies are invalid", func(t *testing.T) {
		runtimeMatcher, err := buildRuntimeMatcher(
			config.RuntimeConfig{Match: config.MatchConfig{Strategy: config.MatchStrategyFuzzy}},
			nil,
		)

		require.Error(t, err)
		assert.ErrorContains(t, err, "create fuzzy matcher")
		assert.Nil(t, runtimeMatcher)
	})

	t.Run("should return error when hybrid matcher dependencies are invalid", func(t *testing.T) {
		runtimeMatcher, err := buildRuntimeMatcher(
			config.RuntimeConfig{Match: config.MatchConfig{Strategy: config.MatchStrategyHybrid}},
			nil,
		)

		require.Error(t, err)
		assert.ErrorContains(t, err, "create exact matcher")
		assert.Nil(t, runtimeMatcher)
	})

	t.Run("should return error when runtime match strategy is unsupported", func(t *testing.T) {
		runtimeMatcher, err := buildRuntimeMatcher(
			config.RuntimeConfig{Match: config.MatchConfig{Strategy: config.MatchStrategy("unknown")}},
			logger.NewNoop(),
		)

		require.Error(t, err)
		assert.ErrorContains(t, err, "unsupported runtime match strategy")
		assert.Nil(t, runtimeMatcher)
	})

	t.Run("should return error when runtime match strategy is unresolved", func(t *testing.T) {
		runtimeMatcher, err := buildRuntimeMatcher(
			config.RuntimeConfig{},
			logger.NewNoop(),
		)

		require.Error(t, err)
		assert.ErrorContains(t, err, "unresolved runtime match strategy")
		assert.Nil(t, runtimeMatcher)
	})
}

func Test_Runtime_Config(t *testing.T) {
	setIsolatedGlobalConfigHome(t)

	t.Run("should return error when runtime config context is nil", func(t *testing.T) {
		var runtimeContext context.Context

		_, err := NewRuntime().Config(runtimeContext, newRuntimeConfigCommand(t))

		require.Error(t, err)
		assert.ErrorIs(t, err, ErrRuntimeContextRequired)
	})

	t.Run("should propagate canceled context when resolving local config", func(t *testing.T) {
		setWorkingDirectory(t, t.TempDir())

		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		_, err := NewRuntime().Config(ctx, newRuntimeConfigCommand(t))

		require.Error(t, err)
		assert.ErrorIs(t, err, context.Canceled)
	})

	t.Run("should default match strategy to hybrid when no source overrides it", func(t *testing.T) {
		setWorkingDirectory(t, t.TempDir())

		runtimeConfig, err := NewRuntime().Config(t.Context(), newRuntimeConfigCommand(t))

		require.NoError(t, err)
		assert.Equal(t, config.MatchStrategyHybrid, runtimeConfig.Match.Strategy)
	})

	t.Run("should keep worktree layout unresolved when no source overrides it", func(t *testing.T) {
		setWorkingDirectory(t, t.TempDir())

		runtimeConfig, err := NewRuntime().Config(t.Context(), newRuntimeConfigCommand(t))

		require.NoError(t, err)
		assert.Empty(t, runtimeConfig.Worktree.Layout)
	})

	t.Run("should keep worktree subdir directory unresolved when no source overrides it", func(t *testing.T) {
		setWorkingDirectory(t, t.TempDir())

		runtimeConfig, err := NewRuntime().Config(t.Context(), newRuntimeConfigCommand(t))

		require.NoError(t, err)
		assert.Empty(t, runtimeConfig.Worktree.SubdirDir)
	})

	t.Run("should keep worktree slugify disabled when no source overrides it", func(t *testing.T) {
		setWorkingDirectory(t, t.TempDir())

		runtimeConfig, err := NewRuntime().Config(t.Context(), newRuntimeConfigCommand(t))

		require.NoError(t, err)
		assert.False(t, runtimeConfig.Worktree.Slugify)
	})

	t.Run("should apply last layer value when debug flag is not provided", func(t *testing.T) {
		setWorkingDirectory(t, t.TempDir())

		debugEnabledLowPriority := false
		debugEnabledHighPriority := true

		rt := newTestRuntime(
			config.LayerConfig{Debug: config.DebugLayerConfig{Enabled: &debugEnabledLowPriority}},
			config.LayerConfig{Debug: config.DebugLayerConfig{Enabled: &debugEnabledHighPriority}},
		)

		runtimeConfig, err := rt.Config(t.Context(), newRuntimeConfigCommand(t))

		require.NoError(t, err)
		assert.True(t, runtimeConfig.Debug.Enabled)
	})

	t.Run("should apply last layer value when match strategy flag is not provided", func(t *testing.T) {
		setWorkingDirectory(t, t.TempDir())

		rt := newTestRuntime(
			config.LayerConfig{Match: config.MatchLayerConfig{Strategy: matchStrategyPointer(config.MatchStrategyExact)}},
			config.LayerConfig{Match: config.MatchLayerConfig{Strategy: matchStrategyPointer(config.MatchStrategyFuzzy)}},
		)

		runtimeConfig, err := rt.Config(t.Context(), newRuntimeConfigCommand(t))

		require.NoError(t, err)
		assert.Equal(t, config.MatchStrategyFuzzy, runtimeConfig.Match.Strategy)
	})

	t.Run("should apply last layer value when worktree layout is not provided by higher-priority layers", func(t *testing.T) {
		setWorkingDirectory(t, t.TempDir())

		siblingLayout := wt.WorktreeLayoutSibling
		subdirLayout := wt.WorktreeLayoutSubdir

		rt := newTestRuntime(
			config.LayerConfig{Worktree: config.WorktreeLayerConfig{Layout: &siblingLayout}},
			config.LayerConfig{},
			config.LayerConfig{Worktree: config.WorktreeLayerConfig{Layout: &subdirLayout}},
		)

		runtimeConfig, err := rt.Config(t.Context(), newRuntimeConfigCommand(t))

		require.NoError(t, err)
		assert.Equal(t, wt.WorktreeLayoutSubdir, runtimeConfig.Worktree.Layout)
	})

	t.Run("should enable debug when --debug is provided", func(t *testing.T) {
		setWorkingDirectory(t, t.TempDir())

		rt := newTestRuntime(config.DefaultLayerConfig())

		runtimeConfig, err := rt.Config(t.Context(), newRuntimeConfigCommand(t, "--debug"))

		require.NoError(t, err)
		assert.True(t, runtimeConfig.Debug.Enabled)
	})

	t.Run("should apply match strategy when --match-strategy is provided", func(t *testing.T) {
		setWorkingDirectory(t, t.TempDir())

		rt := newTestRuntime(config.DefaultLayerConfig())

		runtimeConfig, err := rt.Config(t.Context(), newRuntimeConfigCommand(t, "--match-strategy", "fuzzy"))

		require.NoError(t, err)
		assert.Equal(t, config.MatchStrategyFuzzy, runtimeConfig.Match.Strategy)
	})

	t.Run("should normalize match strategy input from flags", func(t *testing.T) {
		setWorkingDirectory(t, t.TempDir())

		rt := newTestRuntime(config.DefaultLayerConfig())

		runtimeConfig, err := rt.Config(t.Context(), newRuntimeConfigCommand(t, "--match-strategy", "HyBrId"))

		require.NoError(t, err)
		assert.Equal(t, config.MatchStrategyHybrid, runtimeConfig.Match.Strategy)
	})

	t.Run("should return error when --match-strategy is invalid", func(t *testing.T) {
		setWorkingDirectory(t, t.TempDir())

		rt := newTestRuntime(config.DefaultLayerConfig())

		_, err := rt.Config(t.Context(), newRuntimeConfigCommand(t, "--match-strategy", "unsupported"))

		require.Error(t, err)
		assert.ErrorContains(t, err, "match-strategy")
		assert.ErrorContains(t, err, "supported: exact, hybrid, fuzzy")
	})

	t.Run("should disable debug when --debug=false overrides lower layer", func(t *testing.T) {
		setWorkingDirectory(t, t.TempDir())

		debugEnabled := true
		rt := newTestRuntime(config.LayerConfig{
			Debug: config.DebugLayerConfig{Enabled: &debugEnabled},
		})

		runtimeConfig, err := rt.Config(t.Context(), newRuntimeConfigCommand(t, "--debug=false"))

		require.NoError(t, err)
		assert.False(t, runtimeConfig.Debug.Enabled)
	})

	t.Run("should keep lower layer value when debug flag is omitted", func(t *testing.T) {
		setWorkingDirectory(t, t.TempDir())

		debugEnabled := true
		rt := newTestRuntime(config.LayerConfig{
			Debug: config.DebugLayerConfig{Enabled: &debugEnabled},
		})

		runtimeConfig, err := rt.Config(t.Context(), newRuntimeConfigCommand(t))

		require.NoError(t, err)
		assert.True(t, runtimeConfig.Debug.Enabled)
	})

	t.Run("should load debug setting from local config file in repository root", func(t *testing.T) {
		repositoryRoot := createRepository(t)
		writeLocalConfig(t, repositoryRoot, "[debug]\nenabled = true\n")

		nestedDirectory := filepath.Join(repositoryRoot, "nested", "deeper")
		require.NoError(t, os.MkdirAll(nestedDirectory, 0o755))
		setWorkingDirectory(t, nestedDirectory)

		runtimeConfig, err := NewRuntime().Config(t.Context(), newRuntimeConfigCommand(t))

		require.NoError(t, err)
		assert.True(t, runtimeConfig.Debug.Enabled)
	})

	t.Run("should load worktree layout from local config file in repository root", func(t *testing.T) {
		repositoryRoot := createRepository(t)
		writeLocalConfig(t, repositoryRoot, "[worktree]\nlayout = \"sibling\"\n")

		nestedDirectory := filepath.Join(repositoryRoot, "nested", "deeper")
		require.NoError(t, os.MkdirAll(nestedDirectory, 0o755))
		setWorkingDirectory(t, nestedDirectory)

		runtimeConfig, err := NewRuntime().Config(t.Context(), newRuntimeConfigCommand(t))

		require.NoError(t, err)
		assert.Equal(t, wt.WorktreeLayoutSibling, runtimeConfig.Worktree.Layout)
	})

	t.Run("should load worktree slugify from local config file in repository root", func(t *testing.T) {
		repositoryRoot := createRepository(t)
		writeLocalConfig(t, repositoryRoot, "[worktree]\nslugify = true\n")

		nestedDirectory := filepath.Join(repositoryRoot, "nested", "deeper")
		require.NoError(t, os.MkdirAll(nestedDirectory, 0o755))
		setWorkingDirectory(t, nestedDirectory)

		runtimeConfig, err := NewRuntime().Config(t.Context(), newRuntimeConfigCommand(t))

		require.NoError(t, err)
		assert.True(t, runtimeConfig.Worktree.Slugify)
	})

	t.Run("should load worktree subdir directory from local config file in repository root", func(t *testing.T) {
		repositoryRoot := createRepository(t)
		writeLocalConfig(t, repositoryRoot, "[worktree]\nsubdir_dir = \".wt\"\n")

		nestedDirectory := filepath.Join(repositoryRoot, "nested", "deeper")
		require.NoError(t, os.MkdirAll(nestedDirectory, 0o755))
		setWorkingDirectory(t, nestedDirectory)

		runtimeConfig, err := NewRuntime().Config(t.Context(), newRuntimeConfigCommand(t))

		require.NoError(t, err)
		assert.Equal(t, ".wt", runtimeConfig.Worktree.SubdirDir)
	})

	t.Run("should load debug setting from global config file when local source is unavailable", func(t *testing.T) {
		outsideRepositoryDirectory := t.TempDir()
		setWorkingDirectory(t, outsideRepositoryDirectory)

		globalConfigHome := t.TempDir()
		t.Setenv(xdgConfigHomeEnvironmentName, globalConfigHome)
		writeGlobalConfig(t, globalConfigHome, "[debug]\nenabled = true\n")

		runtimeConfig, err := NewRuntime().Config(t.Context(), newRuntimeConfigCommand(t))

		require.NoError(t, err)
		assert.True(t, runtimeConfig.Debug.Enabled)
	})

	t.Run("should load worktree slugify from global config file when local source is unavailable", func(t *testing.T) {
		outsideRepositoryDirectory := t.TempDir()
		setWorkingDirectory(t, outsideRepositoryDirectory)

		globalConfigHome := t.TempDir()
		t.Setenv(xdgConfigHomeEnvironmentName, globalConfigHome)
		writeGlobalConfig(t, globalConfigHome, "[worktree]\nslugify = true\n")

		runtimeConfig, err := NewRuntime().Config(t.Context(), newRuntimeConfigCommand(t))

		require.NoError(t, err)
		assert.True(t, runtimeConfig.Worktree.Slugify)
	})

	t.Run("should load worktree subdir directory from global config file when local source is unavailable", func(t *testing.T) {
		outsideRepositoryDirectory := t.TempDir()
		setWorkingDirectory(t, outsideRepositoryDirectory)

		globalConfigHome := t.TempDir()
		t.Setenv(xdgConfigHomeEnvironmentName, globalConfigHome)
		writeGlobalConfig(t, globalConfigHome, "[worktree]\nsubdir_dir = \".trees\"\n")

		runtimeConfig, err := NewRuntime().Config(t.Context(), newRuntimeConfigCommand(t))

		require.NoError(t, err)
		assert.Equal(t, ".trees", runtimeConfig.Worktree.SubdirDir)
	})

	t.Run("should allow local config value to override global config value", func(t *testing.T) {
		repositoryRoot := createRepository(t)
		writeLocalConfig(t, repositoryRoot, "[debug]\nenabled = false\n")
		setWorkingDirectory(t, repositoryRoot)

		globalConfigHome := t.TempDir()
		t.Setenv(xdgConfigHomeEnvironmentName, globalConfigHome)
		writeGlobalConfig(t, globalConfigHome, "[debug]\nenabled = true\n")

		runtimeConfig, err := NewRuntime().Config(t.Context(), newRuntimeConfigCommand(t))

		require.NoError(t, err)
		assert.False(t, runtimeConfig.Debug.Enabled)
	})

	t.Run("should allow local worktree layout to override global worktree layout", func(t *testing.T) {
		repositoryRoot := createRepository(t)
		writeLocalConfig(t, repositoryRoot, "[worktree]\nlayout = \"subdir\"\n")
		setWorkingDirectory(t, repositoryRoot)

		globalConfigHome := t.TempDir()
		t.Setenv(xdgConfigHomeEnvironmentName, globalConfigHome)
		writeGlobalConfig(t, globalConfigHome, "[worktree]\nlayout = \"sibling\"\n")

		runtimeConfig, err := NewRuntime().Config(t.Context(), newRuntimeConfigCommand(t))

		require.NoError(t, err)
		assert.Equal(t, wt.WorktreeLayoutSubdir, runtimeConfig.Worktree.Layout)
	})

	t.Run("should allow local worktree sibling format to override global worktree sibling format", func(t *testing.T) {
		repositoryRoot := createRepository(t)
		writeLocalConfig(t, repositoryRoot, "[worktree]\nsibling_format = \"local-${WORKTREE}-from-${REPO}\"\n")
		setWorkingDirectory(t, repositoryRoot)

		globalConfigHome := t.TempDir()
		t.Setenv(xdgConfigHomeEnvironmentName, globalConfigHome)
		writeGlobalConfig(t, globalConfigHome, "[worktree]\nsibling_format = \"global-${WORKTREE}\"\n")

		runtimeConfig, err := NewRuntime().Config(t.Context(), newRuntimeConfigCommand(t))

		require.NoError(t, err)
		assert.Equal(t, "local-${WORKTREE}-from-${REPO}", runtimeConfig.Worktree.SiblingFormat)
	})

	t.Run("should allow local worktree slugify to override global worktree slugify", func(t *testing.T) {
		repositoryRoot := createRepository(t)
		writeLocalConfig(t, repositoryRoot, "[worktree]\nslugify = false\n")
		setWorkingDirectory(t, repositoryRoot)

		globalConfigHome := t.TempDir()
		t.Setenv(xdgConfigHomeEnvironmentName, globalConfigHome)
		writeGlobalConfig(t, globalConfigHome, "[worktree]\nslugify = true\n")

		runtimeConfig, err := NewRuntime().Config(t.Context(), newRuntimeConfigCommand(t))

		require.NoError(t, err)
		assert.False(t, runtimeConfig.Worktree.Slugify)
	})

	t.Run("should allow local worktree subdir directory to override global worktree subdir directory", func(t *testing.T) {
		repositoryRoot := createRepository(t)
		writeLocalConfig(t, repositoryRoot, "[worktree]\nsubdir_dir = \".wt\"\n")
		setWorkingDirectory(t, repositoryRoot)

		globalConfigHome := t.TempDir()
		t.Setenv(xdgConfigHomeEnvironmentName, globalConfigHome)
		writeGlobalConfig(t, globalConfigHome, "[worktree]\nsubdir_dir = \".worktrees\"\n")

		runtimeConfig, err := NewRuntime().Config(t.Context(), newRuntimeConfigCommand(t))

		require.NoError(t, err)
		assert.Equal(t, ".wt", runtimeConfig.Worktree.SubdirDir)
	})

	t.Run("should allow flag value to override global and local config values", func(t *testing.T) {
		repositoryRoot := createRepository(t)
		writeLocalConfig(t, repositoryRoot, "[debug]\nenabled = true\n")
		setWorkingDirectory(t, repositoryRoot)

		globalConfigHome := t.TempDir()
		t.Setenv(xdgConfigHomeEnvironmentName, globalConfigHome)
		writeGlobalConfig(t, globalConfigHome, "[debug]\nenabled = true\n")

		runtimeConfig, err := NewRuntime().Config(t.Context(), newRuntimeConfigCommand(t, "--debug=false"))

		require.NoError(t, err)
		assert.False(t, runtimeConfig.Debug.Enabled)
	})

	t.Run("should allow match strategy flag to override global and local config values", func(t *testing.T) {
		repositoryRoot := createRepository(t)
		writeLocalConfig(t, repositoryRoot, "[match]\nstrategy = \"exact\"\n")
		setWorkingDirectory(t, repositoryRoot)

		globalConfigHome := t.TempDir()
		t.Setenv(xdgConfigHomeEnvironmentName, globalConfigHome)
		writeGlobalConfig(t, globalConfigHome, "[match]\nstrategy = \"fuzzy\"\n")

		runtimeConfig, err := NewRuntime().Config(t.Context(), newRuntimeConfigCommand(t, "--match-strategy", "hybrid"))

		require.NoError(t, err)
		assert.Equal(t, config.MatchStrategyHybrid, runtimeConfig.Match.Strategy)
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

		runtimeConfig, err := NewRuntime().Config(t.Context(), newRuntimeConfigCommand(t))

		require.NoError(t, err)
		assert.True(t, runtimeConfig.Debug.Enabled)
	})

	t.Run("should skip global config source when both config home and home are unset", func(t *testing.T) {
		outsideRepositoryDirectory := t.TempDir()
		setWorkingDirectory(t, outsideRepositoryDirectory)

		t.Setenv(xdgConfigHomeEnvironmentName, "")
		t.Setenv(homeEnvironmentName, "")

		runtimeConfig, err := NewRuntime().Config(t.Context(), newRuntimeConfigCommand(t))

		require.NoError(t, err)
		assert.False(t, runtimeConfig.Debug.Enabled)
	})

	t.Run("should allow flag value to override local config file", func(t *testing.T) {
		repositoryRoot := createRepository(t)
		writeLocalConfig(t, repositoryRoot, "[debug]\nenabled = true\n")
		setWorkingDirectory(t, repositoryRoot)

		runtimeConfig, err := NewRuntime().Config(t.Context(), newRuntimeConfigCommand(t, "--debug=false"))

		require.NoError(t, err)
		assert.False(t, runtimeConfig.Debug.Enabled)
	})

	t.Run("should return error with path when local config file is malformed", func(t *testing.T) {
		repositoryRoot := createRepository(t)
		localConfigPath := filepath.Join(repositoryRoot, localConfigFileName)
		require.NoError(t, os.WriteFile(localConfigPath, []byte("[debug]\nenabled = \"yes\"\n"), 0o644))
		setWorkingDirectory(t, repositoryRoot)

		_, err := NewRuntime().Config(t.Context(), newRuntimeConfigCommand(t))

		require.Error(t, err)
		assert.ErrorContains(t, err, localConfigPath)
	})

	t.Run("should return error with path when local match strategy is invalid", func(t *testing.T) {
		repositoryRoot := createRepository(t)
		localConfigPath := filepath.Join(repositoryRoot, localConfigFileName)
		require.NoError(t, os.WriteFile(localConfigPath, []byte("[match]\nstrategy = \"unknown\"\n"), 0o644))
		setWorkingDirectory(t, repositoryRoot)

		_, err := NewRuntime().Config(t.Context(), newRuntimeConfigCommand(t))

		require.Error(t, err)
		assert.ErrorContains(t, err, localConfigPath)
		assert.ErrorContains(t, err, "invalid match strategy")
	})

	t.Run("should return error with path when local worktree layout is invalid", func(t *testing.T) {
		repositoryRoot := createRepository(t)
		localConfigPath := filepath.Join(repositoryRoot, localConfigFileName)
		require.NoError(t, os.WriteFile(localConfigPath, []byte("[worktree]\nlayout = \"unknown\"\n"), 0o644))
		setWorkingDirectory(t, repositoryRoot)

		_, err := NewRuntime().Config(t.Context(), newRuntimeConfigCommand(t))

		require.Error(t, err)
		assert.ErrorContains(t, err, localConfigPath)
		assert.ErrorContains(t, err, "invalid worktree layout")
	})

	t.Run("should return error with path when global config file is malformed", func(t *testing.T) {
		outsideRepositoryDirectory := t.TempDir()
		setWorkingDirectory(t, outsideRepositoryDirectory)

		globalConfigHome := t.TempDir()
		t.Setenv(xdgConfigHomeEnvironmentName, globalConfigHome)
		globalConfigPath := writeGlobalConfig(t, globalConfigHome, "[debug]\nenabled = \"yes\"\n")

		_, err := NewRuntime().Config(t.Context(), newRuntimeConfigCommand(t))

		require.Error(t, err)
		assert.ErrorContains(t, err, globalConfigPath)
	})

	t.Run("should return error with path when global match strategy is invalid", func(t *testing.T) {
		outsideRepositoryDirectory := t.TempDir()
		setWorkingDirectory(t, outsideRepositoryDirectory)

		globalConfigHome := t.TempDir()
		t.Setenv(xdgConfigHomeEnvironmentName, globalConfigHome)
		globalConfigPath := writeGlobalConfig(t, globalConfigHome, "[match]\nstrategy = \"unknown\"\n")

		_, err := NewRuntime().Config(t.Context(), newRuntimeConfigCommand(t))

		require.Error(t, err)
		assert.ErrorContains(t, err, globalConfigPath)
		assert.ErrorContains(t, err, "invalid match strategy")
	})

	t.Run("should return error with path when global worktree layout is invalid", func(t *testing.T) {
		outsideRepositoryDirectory := t.TempDir()
		setWorkingDirectory(t, outsideRepositoryDirectory)

		globalConfigHome := t.TempDir()
		t.Setenv(xdgConfigHomeEnvironmentName, globalConfigHome)
		globalConfigPath := writeGlobalConfig(t, globalConfigHome, "[worktree]\nlayout = \"unknown\"\n")

		_, err := NewRuntime().Config(t.Context(), newRuntimeConfigCommand(t))

		require.Error(t, err)
		assert.ErrorContains(t, err, globalConfigPath)
		assert.ErrorContains(t, err, "invalid worktree layout")
	})

	t.Run("should skip local config source when command runs outside repository", func(t *testing.T) {
		outsideRepositoryDirectory := t.TempDir()
		setWorkingDirectory(t, outsideRepositoryDirectory)

		runtimeConfig, err := NewRuntime().Config(t.Context(), newRuntimeConfigCommand(t))

		require.NoError(t, err)
		assert.False(t, runtimeConfig.Debug.Enabled)
	})

	t.Run("should discover worktree root when linked worktree .git marker is a file", func(t *testing.T) {
		_, linkedWorktreeDirectory := createLinkedWorktreeLayout(t)
		writeLocalConfig(t, linkedWorktreeDirectory, "[debug]\nenabled = true\n")

		nestedDirectory := filepath.Join(linkedWorktreeDirectory, "nested")
		require.NoError(t, os.MkdirAll(nestedDirectory, 0o755))
		setWorkingDirectory(t, nestedDirectory)

		runtimeConfig, err := NewRuntime().Config(t.Context(), newRuntimeConfigCommand(t))

		require.NoError(t, err)
		assert.True(t, runtimeConfig.Debug.Enabled)
	})

	t.Run("should load local config from primary worktree when linked worktree config is unavailable", func(t *testing.T) {
		primaryWorktreeDirectory, linkedWorktreeDirectory := createLinkedWorktreeLayout(t)
		writeLocalConfig(t, primaryWorktreeDirectory, "[debug]\nenabled = true\n")
		setWorkingDirectory(t, linkedWorktreeDirectory)

		runtimeConfig, err := NewRuntime().Config(t.Context(), newRuntimeConfigCommand(t))

		require.NoError(t, err)
		assert.True(t, runtimeConfig.Debug.Enabled)
	})

	t.Run("should prioritize linked worktree local config over primary worktree local config", func(t *testing.T) {
		primaryWorktreeDirectory, linkedWorktreeDirectory := createLinkedWorktreeLayout(t)
		writeLocalConfig(t, primaryWorktreeDirectory, "[debug]\nenabled = false\n")
		writeLocalConfig(t, linkedWorktreeDirectory, "[debug]\nenabled = true\n")
		setWorkingDirectory(t, linkedWorktreeDirectory)

		runtimeConfig, err := NewRuntime().Config(t.Context(), newRuntimeConfigCommand(t))

		require.NoError(t, err)
		assert.True(t, runtimeConfig.Debug.Enabled)
	})

	t.Run("should prioritize linked worktree local slugify over primary worktree local slugify", func(t *testing.T) {
		primaryWorktreeDirectory, linkedWorktreeDirectory := createLinkedWorktreeLayout(t)
		writeLocalConfig(t, primaryWorktreeDirectory, "[worktree]\nslugify = false\n")
		writeLocalConfig(t, linkedWorktreeDirectory, "[worktree]\nslugify = true\n")
		setWorkingDirectory(t, linkedWorktreeDirectory)

		runtimeConfig, err := NewRuntime().Config(t.Context(), newRuntimeConfigCommand(t))

		require.NoError(t, err)
		assert.True(t, runtimeConfig.Worktree.Slugify)
	})

	t.Run("should prioritize linked worktree local subdir directory over primary worktree local subdir directory", func(t *testing.T) {
		primaryWorktreeDirectory, linkedWorktreeDirectory := createLinkedWorktreeLayout(t)
		writeLocalConfig(t, primaryWorktreeDirectory, "[worktree]\nsubdir_dir = \".worktrees\"\n")
		writeLocalConfig(t, linkedWorktreeDirectory, "[worktree]\nsubdir_dir = \".wt\"\n")
		setWorkingDirectory(t, linkedWorktreeDirectory)

		runtimeConfig, err := NewRuntime().Config(t.Context(), newRuntimeConfigCommand(t))

		require.NoError(t, err)
		assert.Equal(t, ".wt", runtimeConfig.Worktree.SubdirDir)
	})
}

func Test_Runtime_PersistLocalWorktreeLayout(t *testing.T) {
	setIsolatedGlobalConfigHome(t)

	t.Run("should create local config file when repository does not have one", func(t *testing.T) {
		repositoryRoot := createRepository(t)
		setWorkingDirectory(t, repositoryRoot)

		err := NewRuntime().PersistLocalWorktreeLayout(wt.WorktreeLayoutSibling)

		require.NoError(t, err)

		layerConfig := readLocalLayerConfig(t, filepath.Join(repositoryRoot, localConfigFileName))
		assert.Nil(t, layerConfig.Debug.Enabled)
		assert.Nil(t, layerConfig.Match.Strategy)
		if assert.NotNil(t, layerConfig.Worktree.Layout) {
			assert.Equal(t, wt.WorktreeLayoutSibling, *layerConfig.Worktree.Layout)
		}
	})

	t.Run("should update existing local config and preserve unrelated settings", func(t *testing.T) {
		repositoryRoot := createRepository(t)
		writeLocalConfig(
			t,
			repositoryRoot,
			"[debug]\nenabled = true\n\n[match]\nstrategy = \"fuzzy\"\n\n[worktree]\nsibling_format = \"wt-${WORKTREE}-from-${REPO}\"\n",
		)
		setWorkingDirectory(t, repositoryRoot)

		err := NewRuntime().PersistLocalWorktreeLayout(wt.WorktreeLayoutSubdir)

		require.NoError(t, err)

		layerConfig := readLocalLayerConfig(t, filepath.Join(repositoryRoot, localConfigFileName))
		if assert.NotNil(t, layerConfig.Debug.Enabled) {
			assert.True(t, *layerConfig.Debug.Enabled)
		}
		if assert.NotNil(t, layerConfig.Match.Strategy) {
			assert.Equal(t, config.MatchStrategyFuzzy, *layerConfig.Match.Strategy)
		}
		if assert.NotNil(t, layerConfig.Worktree.Layout) {
			assert.Equal(t, wt.WorktreeLayoutSubdir, *layerConfig.Worktree.Layout)
		}
		if assert.NotNil(t, layerConfig.Worktree.SiblingFormat) {
			assert.Equal(t, "wt-${WORKTREE}-from-${REPO}", *layerConfig.Worktree.SiblingFormat)
		}
	})

	t.Run("should return error when local config file is malformed", func(t *testing.T) {
		repositoryRoot := createRepository(t)
		localConfigPath := filepath.Join(repositoryRoot, localConfigFileName)
		malformedContent := "[debug]\nenabled = \"yes\"\n"
		require.NoError(t, os.WriteFile(localConfigPath, []byte(malformedContent), 0o644))
		setWorkingDirectory(t, repositoryRoot)

		err := NewRuntime().PersistLocalWorktreeLayout(wt.WorktreeLayoutSibling)

		require.Error(t, err)
		assert.ErrorContains(t, err, localConfigPath)

		persistedContent, readErr := os.ReadFile(localConfigPath)
		require.NoError(t, readErr)
		assert.Equal(t, malformedContent, string(persistedContent))
	})

	t.Run("should return error when persisting local config outside repository", func(t *testing.T) {
		outsideRepositoryDirectory := t.TempDir()
		setWorkingDirectory(t, outsideRepositoryDirectory)

		err := NewRuntime().PersistLocalWorktreeLayout(wt.WorktreeLayoutSibling)

		require.Error(t, err)
		assert.ErrorIs(t, err, ErrPersistLocalConfigOutsideRepository)
	})

	t.Run("should return error when worktree layout is unsupported", func(t *testing.T) {
		err := NewRuntime().PersistLocalWorktreeLayout(wt.WorktreeLayout("unknown"))

		require.Error(t, err)
		assert.ErrorContains(t, err, "unsupported runtime worktree layout")
	})

	t.Run("should return error when worktree layout is empty", func(t *testing.T) {
		err := NewRuntime().PersistLocalWorktreeLayout("")

		require.Error(t, err)
		assert.ErrorIs(t, err, ErrRuntimeWorktreeLayoutRequired)
	})

	t.Run("should write to linked worktree local config when linked local config exists", func(t *testing.T) {
		primaryWorktreeDirectory, linkedWorktreeDirectory := createLinkedWorktreeLayout(t)
		writeLocalConfig(t, linkedWorktreeDirectory, "[debug]\nenabled = true\n\n[worktree]\nsibling_format = \"${REPO}-${WORKTREE}\"\n")
		setWorkingDirectory(t, linkedWorktreeDirectory)

		err := NewRuntime().PersistLocalWorktreeLayout(wt.WorktreeLayoutSibling)

		require.NoError(t, err)

		linkedLayerConfig := readLocalLayerConfig(t, filepath.Join(linkedWorktreeDirectory, localConfigFileName))
		if assert.NotNil(t, linkedLayerConfig.Debug.Enabled) {
			assert.True(t, *linkedLayerConfig.Debug.Enabled)
		}
		if assert.NotNil(t, linkedLayerConfig.Worktree.Layout) {
			assert.Equal(t, wt.WorktreeLayoutSibling, *linkedLayerConfig.Worktree.Layout)
		}
		if assert.NotNil(t, linkedLayerConfig.Worktree.SiblingFormat) {
			assert.Equal(t, "${REPO}-${WORKTREE}", *linkedLayerConfig.Worktree.SiblingFormat)
		}

		_, statErr := os.Stat(filepath.Join(primaryWorktreeDirectory, localConfigFileName))
		assert.ErrorIs(t, statErr, os.ErrNotExist)
	})

	t.Run("should write to primary worktree local config when linked local config does not exist", func(t *testing.T) {
		primaryWorktreeDirectory, linkedWorktreeDirectory := createLinkedWorktreeLayout(t)
		setWorkingDirectory(t, linkedWorktreeDirectory)

		err := NewRuntime().PersistLocalWorktreeLayout(wt.WorktreeLayoutSubdir)

		require.NoError(t, err)

		primaryLayerConfig := readLocalLayerConfig(t, filepath.Join(primaryWorktreeDirectory, localConfigFileName))
		if assert.NotNil(t, primaryLayerConfig.Worktree.Layout) {
			assert.Equal(t, wt.WorktreeLayoutSubdir, *primaryLayerConfig.Worktree.Layout)
		}

		_, statErr := os.Stat(filepath.Join(linkedWorktreeDirectory, localConfigFileName))
		assert.ErrorIs(t, statErr, os.ErrNotExist)
	})
}

func newRuntimeConfigCommand(t *testing.T, args ...string) *cobra.Command {
	t.Helper()

	cmd := &cobra.Command{Use: "wt"}
	cmd.Flags().Bool(debugFlagName, false, "Enable debug logging")
	cmd.Flags().String(matchStrategyFlagName, string(config.MatchStrategyHybrid), "Match strategy override (exact|hybrid|fuzzy)")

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

func readLocalLayerConfig(t *testing.T, path string) config.LayerConfig {
	t.Helper()

	content, err := os.ReadFile(path)
	require.NoError(t, err)

	layerConfig, err := config.ParseLayerConfigTOML(content)
	require.NoError(t, err)

	return layerConfig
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
