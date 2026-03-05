package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/apzelos/wt/internal/command"
	"github.com/apzelos/wt/internal/prompt"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_BuildCLI(t *testing.T) {
	setIsolatedGlobalConfigHome(t)

	t.Run("should register debug persistent flag on root command", func(t *testing.T) {
		cmd, err := buildCLI()

		require.NoError(t, err)

		debugFlag := cmd.PersistentFlags().Lookup(debugFlagName)
		require.NotNil(t, debugFlag)
		assert.Equal(t, "bool", debugFlag.Value.Type())
	})

	t.Run("should register match strategy persistent flag on root command", func(t *testing.T) {
		cmd, err := buildCLI()

		require.NoError(t, err)

		strategyFlag := cmd.PersistentFlags().Lookup(matchStrategyFlagName)
		require.NotNil(t, strategyFlag)
		assert.Equal(t, "string", strategyFlag.Value.Type())
	})

	t.Run("should register create flag on root command", func(t *testing.T) {
		cmd, err := buildCLI()

		require.NoError(t, err)

		createFlag := cmd.Flags().Lookup(createFlagName)
		require.NotNil(t, createFlag)
		assert.Equal(t, createFlagShort, createFlag.Shorthand)
		assert.Equal(t, "bool", createFlag.Value.Type())
	})

	t.Run("should include init, version, and config subcommands when cli is built", func(t *testing.T) {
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

		configCommand, _, err := cmd.Find([]string{"config"})
		require.NoError(t, err)
		require.NotNil(t, configCommand)
		assert.Equal(t, "config", configCommand.Name())
	})

	t.Run("should execute version subcommand when cli is built", func(t *testing.T) {
		setWorkingDirectory(t, t.TempDir())

		cmd, err := buildCLI()

		require.NoError(t, err)

		stdout, stderr, err := executeCommand(cmd, "version")

		require.NoError(t, err)
		assert.Contains(t, stdout, "wt ")
		assert.Empty(t, stderr)
	})

	t.Run("should execute config subcommand when cli is built", func(t *testing.T) {
		setWorkingDirectory(t, t.TempDir())

		cmd, err := buildCLI()

		require.NoError(t, err)

		stdout, stderr, err := executeCommand(cmd, "config")

		require.NoError(t, err)
		assert.Equal(t, "[debug]\nenabled = false\n\n[match]\nstrategy = 'hybrid'\n", stdout)
		assert.Empty(t, stderr)
	})

	t.Run("should print config with debug enabled when --debug is provided", func(t *testing.T) {
		setWorkingDirectory(t, t.TempDir())

		t.Setenv("XDG_STATE_HOME", t.TempDir())

		cmd, err := buildCLI()
		require.NoError(t, err)

		stdout, stderr, err := executeCommand(cmd, "--debug", "config")

		require.NoError(t, err)
		assert.Equal(t, "[debug]\nenabled = true\n\n[match]\nstrategy = 'hybrid'\n", stdout)
		assert.Empty(t, stderr)
	})

	t.Run("should treat reserved command names as query input when argument separator is used", func(t *testing.T) {
		repositoryRoot := createRepository(t)
		setWorkingDirectory(t, repositoryRoot)

		cmd, err := buildCLI()
		require.NoError(t, err)

		stdout, stderr, err := executeCommand(cmd, "--", "version")

		require.Error(t, err)
		assert.ErrorContains(t, err, "no worktree matches query \"version\"")
		assert.Empty(t, stdout)
		assert.Empty(t, stderr)
	})

	t.Run("should return explicit error when branch match requires interactive prompt in non-interactive mode", func(t *testing.T) {
		repositoryRoot := createRepository(t)
		runGitCommand(t, repositoryRoot, "-c", "user.name=CLI Test", "-c", "user.email=cli-test@example.com", "commit", "--allow-empty", "-m", "init")
		runGitCommand(t, repositoryRoot, "branch", "feature/login")
		setWorkingDirectory(t, repositoryRoot)

		cmd, err := buildCLI()
		require.NoError(t, err)

		stdout, stderr, err := executeCommand(cmd, "feature/login")

		require.Error(t, err)
		assert.ErrorIs(t, err, prompt.ErrInteractivePromptRequired)
		assert.Empty(t, stdout)
		assert.Empty(t, stderr)
	})

	t.Run("should return exact worktree path in create mode without interactive prompts", func(t *testing.T) {
		primaryWorktreeDirectory, _ := createLinkedWorktreeLayout(t)
		setWorkingDirectory(t, primaryWorktreeDirectory)
		expectedWorktreePath := mustResolvePath(t, primaryWorktreeDirectory)

		cmd, err := buildCLI()
		require.NoError(t, err)

		stdout, stderr, err := executeCommand(cmd, "--create", "main")

		require.NoError(t, err)
		assert.Equal(t, expectedWorktreePath+"\n", stdout)
		assert.Empty(t, stderr)
	})

	t.Run("should return explicit error for exact local branch in create mode", func(t *testing.T) {
		repositoryRoot := createRepository(t)
		runGitCommand(t, repositoryRoot, "-c", "user.name=CLI Test", "-c", "user.email=cli-test@example.com", "commit", "--allow-empty", "-m", "init")
		runGitCommand(t, repositoryRoot, "branch", "feature/login")
		setWorkingDirectory(t, repositoryRoot)

		cmd, err := buildCLI()
		require.NoError(t, err)

		stdout, stderr, err := executeCommand(cmd, "--create", "feature/login")

		require.Error(t, err)
		assert.ErrorIs(t, err, command.ErrRootCreateModeExactBranchExists)
		assert.Empty(t, stdout)
		assert.Empty(t, stderr)
	})

	t.Run("should return explicit error for exact remote branch in create mode", func(t *testing.T) {
		repositoryRoot := createRepository(t)
		runGitCommand(t, repositoryRoot, "-c", "user.name=CLI Test", "-c", "user.email=cli-test@example.com", "commit", "--allow-empty", "-m", "init")

		remoteRepositoryRoot := filepath.Join(t.TempDir(), "remote.git")
		require.NoError(t, os.MkdirAll(remoteRepositoryRoot, 0o755))
		runGitCommand(t, remoteRepositoryRoot, "init", "--bare")

		runGitCommand(t, repositoryRoot, "remote", "add", "origin", remoteRepositoryRoot)
		runGitCommand(t, repositoryRoot, "branch", "feature/remote-only")
		runGitCommand(t, repositoryRoot, "push", "-u", "origin", "feature/remote-only")
		runGitCommand(t, repositoryRoot, "branch", "-D", "feature/remote-only")
		setWorkingDirectory(t, repositoryRoot)

		cmd, err := buildCLI()
		require.NoError(t, err)

		stdout, stderr, err := executeCommand(cmd, "--create", "feature/remote-only")

		require.Error(t, err)
		assert.ErrorIs(t, err, command.ErrRootCreateModeExactBranchExists)
		assert.Empty(t, stdout)
		assert.Empty(t, stderr)
	})

	t.Run("should return non-interactive prompt error when create mode has no exact match", func(t *testing.T) {
		repositoryRoot := createRepository(t)
		runGitCommand(t, repositoryRoot, "-c", "user.name=CLI Test", "-c", "user.email=cli-test@example.com", "commit", "--allow-empty", "-m", "init")
		setWorkingDirectory(t, repositoryRoot)

		cmd, err := buildCLI()
		require.NoError(t, err)

		stdout, stderr, err := executeCommand(cmd, "--create", "brand-new-feature")

		require.Error(t, err)
		assert.ErrorIs(t, err, prompt.ErrInteractivePromptRequired)
		assert.Empty(t, stdout)
		assert.Empty(t, stderr)
	})

	t.Run("should resolve query with fuzzy fallback when exact matching has no result", func(t *testing.T) {
		primaryWorktreeDirectory, _ := createLinkedWorktreeLayout(t)
		setWorkingDirectory(t, primaryWorktreeDirectory)
		expectedWorktreePath := mustResolvePath(t, primaryWorktreeDirectory)

		cmd, err := buildCLI()
		require.NoError(t, err)

		stdout, stderr, err := executeCommand(cmd, "ma")

		require.NoError(t, err)
		assert.Equal(t, expectedWorktreePath+"\n", stdout)
		assert.Empty(t, stderr)
	})

	t.Run("should disable fuzzy fallback when --match-strategy exact is provided", func(t *testing.T) {
		primaryWorktreeDirectory, _ := createLinkedWorktreeLayout(t)
		setWorkingDirectory(t, primaryWorktreeDirectory)

		cmd, err := buildCLI()
		require.NoError(t, err)

		stdout, stderr, err := executeCommand(cmd, "--match-strategy", "exact", "ma")

		require.Error(t, err)
		assert.ErrorContains(t, err, "no worktree matches query \"ma\"")
		assert.Empty(t, stdout)
		assert.Empty(t, stderr)
	})

	t.Run("should allow fuzzy-only matching when --match-strategy fuzzy is provided", func(t *testing.T) {
		primaryWorktreeDirectory, _ := createLinkedWorktreeLayout(t)
		setWorkingDirectory(t, primaryWorktreeDirectory)
		expectedWorktreePath := mustResolvePath(t, primaryWorktreeDirectory)

		cmd, err := buildCLI()
		require.NoError(t, err)

		stdout, stderr, err := executeCommand(cmd, "--match-strategy", "fuzzy", "ma")

		require.NoError(t, err)
		assert.Equal(t, expectedWorktreePath+"\n", stdout)
		assert.Empty(t, stderr)
	})

	t.Run("should allow match strategy flag to override local and global config values", func(t *testing.T) {
		repositoryRoot := createRepository(t)
		writeLocalConfig(t, repositoryRoot, "[match]\nstrategy = \"exact\"\n")
		setWorkingDirectory(t, repositoryRoot)
		expectedWorktreePath := mustResolvePath(t, repositoryRoot)

		globalConfigHome := t.TempDir()
		t.Setenv(xdgConfigHomeEnvironmentName, globalConfigHome)
		writeGlobalConfig(t, globalConfigHome, "[match]\nstrategy = \"fuzzy\"\n")

		cmd, err := buildCLI()
		require.NoError(t, err)

		stdout, stderr, err := executeCommand(cmd, "--match-strategy", "hybrid", "ma")

		require.NoError(t, err)
		assert.Equal(t, expectedWorktreePath+"\n", stdout)
		assert.Empty(t, stderr)
	})

	t.Run("should fail command execution when match strategy flag value is invalid", func(t *testing.T) {
		setWorkingDirectory(t, t.TempDir())

		cmd, err := buildCLI()
		require.NoError(t, err)

		stdout, stderr, err := executeCommand(cmd, "--match-strategy", "unknown", "version")

		require.Error(t, err)
		assert.ErrorContains(t, err, "invalid match strategy")
		assert.Empty(t, stdout)
		assert.Empty(t, stderr)
	})

	t.Run("should reject legacy --matching-strategy flag name", func(t *testing.T) {
		setWorkingDirectory(t, t.TempDir())

		cmd, err := buildCLI()
		require.NoError(t, err)

		stdout, stderr, err := executeCommand(cmd, "--matching-strategy", "fuzzy", "version")

		require.Error(t, err)
		assert.ErrorContains(t, err, "unknown flag: --matching-strategy")
		assert.Empty(t, stdout)
		assert.Empty(t, stderr)
	})

	t.Run("should enable debug logging when --debug is provided", func(t *testing.T) {
		setWorkingDirectory(t, t.TempDir())

		stateHome := t.TempDir()
		t.Setenv("XDG_STATE_HOME", stateHome)

		cmd, err := buildCLI()
		require.NoError(t, err)

		stdout, stderr, err := executeCommand(cmd, "--debug", "version")

		require.NoError(t, err)
		assert.Contains(t, stdout, "wt ")
		assert.Empty(t, stderr)

		debugLogPath := filepath.Join(stateHome, "wt", "debug.log")
		debugLogContent, err := os.ReadFile(debugLogPath)
		require.NoError(t, err)
		assert.Contains(t, string(debugLogContent), "printing version")
	})

	t.Run("should emit matcher decision logs when debug logging is enabled", func(t *testing.T) {
		stateHome := t.TempDir()
		t.Setenv("XDG_STATE_HOME", stateHome)

		primaryWorktreeDirectory, _ := createLinkedWorktreeLayout(t)
		setWorkingDirectory(t, primaryWorktreeDirectory)
		expectedWorktreePath := mustResolvePath(t, primaryWorktreeDirectory)

		cmd, err := buildCLI()
		require.NoError(t, err)

		stdout, stderr, err := executeCommand(cmd, "--debug", "ma")

		require.NoError(t, err)
		assert.Equal(t, expectedWorktreePath+"\n", stdout)
		assert.Empty(t, stderr)

		debugLogPath := filepath.Join(stateHome, "wt", "debug.log")
		debugLogContent, err := os.ReadFile(debugLogPath)
		require.NoError(t, err)
		assert.Contains(t, string(debugLogContent), "matcher decision: strategy=hybrid selected_matcher=1 attempted=2")
		assert.Contains(t, string(debugLogContent), "matcher decision: strategy=fuzzy")
		assert.Contains(t, string(debugLogContent), "normalized_query=\"ma\"")
	})

	t.Run("should keep debug logging disabled when --debug=false is provided", func(t *testing.T) {
		setWorkingDirectory(t, t.TempDir())

		stateHome := t.TempDir()
		t.Setenv("XDG_STATE_HOME", stateHome)

		cmd, err := buildCLI()
		require.NoError(t, err)

		stdout, stderr, err := executeCommand(cmd, "--debug=false", "version")

		require.NoError(t, err)
		assert.Contains(t, stdout, "wt ")
		assert.Empty(t, stderr)

		debugLogPath := filepath.Join(stateHome, "wt", "debug.log")
		_, err = os.Stat(debugLogPath)
		assert.ErrorIs(t, err, os.ErrNotExist)
	})

	t.Run("should enable debug logging from local config when no debug flag is set", func(t *testing.T) {
		stateHome := t.TempDir()
		t.Setenv("XDG_STATE_HOME", stateHome)

		repositoryRoot := createRepository(t)
		writeLocalConfig(t, repositoryRoot, "[debug]\nenabled = true\n")
		setWorkingDirectory(t, repositoryRoot)

		cmd, err := buildCLI()
		require.NoError(t, err)

		stdout, stderr, err := executeCommand(cmd, "version")

		require.NoError(t, err)
		assert.Contains(t, stdout, "wt ")
		assert.Empty(t, stderr)

		debugLogPath := filepath.Join(stateHome, "wt", "debug.log")
		debugLogContent, err := os.ReadFile(debugLogPath)
		require.NoError(t, err)
		assert.Contains(t, string(debugLogContent), "printing version")
	})

	t.Run("should enable debug logging from global config when no debug flag is set", func(t *testing.T) {
		setWorkingDirectory(t, t.TempDir())

		stateHome := t.TempDir()
		t.Setenv("XDG_STATE_HOME", stateHome)

		globalConfigHome := t.TempDir()
		t.Setenv(xdgConfigHomeEnvironmentName, globalConfigHome)
		writeGlobalConfig(t, globalConfigHome, "[debug]\nenabled = true\n")

		cmd, err := buildCLI()
		require.NoError(t, err)

		stdout, stderr, err := executeCommand(cmd, "version")

		require.NoError(t, err)
		assert.Contains(t, stdout, "wt ")
		assert.Empty(t, stderr)

		debugLogPath := filepath.Join(stateHome, "wt", "debug.log")
		debugLogContent, err := os.ReadFile(debugLogPath)
		require.NoError(t, err)
		assert.Contains(t, string(debugLogContent), "printing version")
	})

	t.Run("should allow local config value to override global config value", func(t *testing.T) {
		stateHome := t.TempDir()
		t.Setenv("XDG_STATE_HOME", stateHome)

		repositoryRoot := createRepository(t)
		writeLocalConfig(t, repositoryRoot, "[debug]\nenabled = false\n")
		setWorkingDirectory(t, repositoryRoot)

		globalConfigHome := t.TempDir()
		t.Setenv(xdgConfigHomeEnvironmentName, globalConfigHome)
		writeGlobalConfig(t, globalConfigHome, "[debug]\nenabled = true\n")

		cmd, err := buildCLI()
		require.NoError(t, err)

		stdout, stderr, err := executeCommand(cmd, "version")

		require.NoError(t, err)
		assert.Contains(t, stdout, "wt ")
		assert.Empty(t, stderr)

		debugLogPath := filepath.Join(stateHome, "wt", "debug.log")
		_, err = os.Stat(debugLogPath)
		assert.ErrorIs(t, err, os.ErrNotExist)
	})

	t.Run("should allow debug flag value to override global and local config values", func(t *testing.T) {
		stateHome := t.TempDir()
		t.Setenv("XDG_STATE_HOME", stateHome)

		repositoryRoot := createRepository(t)
		writeLocalConfig(t, repositoryRoot, "[debug]\nenabled = true\n")
		setWorkingDirectory(t, repositoryRoot)

		globalConfigHome := t.TempDir()
		t.Setenv(xdgConfigHomeEnvironmentName, globalConfigHome)
		writeGlobalConfig(t, globalConfigHome, "[debug]\nenabled = true\n")

		cmd, err := buildCLI()
		require.NoError(t, err)

		stdout, stderr, err := executeCommand(cmd, "--debug=false", "version")

		require.NoError(t, err)
		assert.Contains(t, stdout, "wt ")
		assert.Empty(t, stderr)

		debugLogPath := filepath.Join(stateHome, "wt", "debug.log")
		_, err = os.Stat(debugLogPath)
		assert.ErrorIs(t, err, os.ErrNotExist)
	})

	t.Run("should fail command execution when global config file is malformed", func(t *testing.T) {
		setWorkingDirectory(t, t.TempDir())

		globalConfigHome := t.TempDir()
		t.Setenv(xdgConfigHomeEnvironmentName, globalConfigHome)
		globalConfigPath := writeGlobalConfig(t, globalConfigHome, "[debug]\nenabled = \"yes\"\n")

		cmd, err := buildCLI()
		require.NoError(t, err)

		stdout, stderr, err := executeCommand(cmd, "version")

		require.Error(t, err)
		assert.ErrorContains(t, err, globalConfigPath)
		assert.Empty(t, stdout)
		assert.Empty(t, stderr)
	})

	t.Run("should fail command execution when local config file is malformed", func(t *testing.T) {
		repositoryRoot := createRepository(t)
		localConfigPath := filepath.Join(repositoryRoot, localConfigFileName)
		require.NoError(t, os.WriteFile(localConfigPath, []byte("[debug]\nenabled = \"yes\"\n"), 0o644))
		setWorkingDirectory(t, repositoryRoot)

		cmd, err := buildCLI()
		require.NoError(t, err)

		stdout, stderr, err := executeCommand(cmd, "version")

		require.Error(t, err)
		assert.ErrorContains(t, err, localConfigPath)
		assert.Empty(t, stdout)
		assert.Empty(t, stderr)
	})

	t.Run("should fail config command execution when local config file is malformed", func(t *testing.T) {
		repositoryRoot := createRepository(t)
		localConfigPath := filepath.Join(repositoryRoot, localConfigFileName)
		require.NoError(t, os.WriteFile(localConfigPath, []byte("[debug]\nenabled = \"yes\"\n"), 0o644))
		setWorkingDirectory(t, repositoryRoot)

		cmd, err := buildCLI()
		require.NoError(t, err)

		stdout, stderr, err := executeCommand(cmd, "config")

		require.Error(t, err)
		assert.ErrorContains(t, err, localConfigPath)
		assert.Empty(t, stdout)
		assert.Empty(t, stderr)
	})
}

func mustResolvePath(t *testing.T, path string) string {
	t.Helper()

	resolvedPath, err := filepath.EvalSymlinks(path)
	require.NoError(t, err)

	return resolvedPath
}
