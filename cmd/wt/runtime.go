package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/apzelos/wt"
	"github.com/apzelos/wt/internal/config"
	"github.com/apzelos/wt/internal/git"
	"github.com/apzelos/wt/internal/logger"
	"github.com/apzelos/wt/internal/match"
	"github.com/spf13/cobra"
)

type Runtime struct {
	layers []config.LayerConfig
}

const (
	debugFlagName         = "debug"
	matchStrategyFlagName = "match-strategy"

	localConfigFileName = ".wt.toml"
	localConfigFileMode = 0o600

	globalConfigDirectoryName = "wt"
	globalConfigFileName      = "config.toml"

	xdgConfigHomeEnvironmentName = "XDG_CONFIG_HOME"
	homeEnvironmentName          = "HOME"
	homeConfigDirectoryName      = ".config"
)

var (
	ErrRuntimeWorktreeLayoutRequired       = errors.New("worktree layout is required")
	ErrPersistLocalConfigOutsideRepository = errors.New("cannot write local config outside a git repository")
	ErrUnsupportedRuntimeMatchStrategy     = errors.New("unsupported runtime match strategy")
	ErrRuntimeContextRequired              = errors.New("context is required")
)

func NewRuntime() *Runtime {
	return &Runtime{layers: []config.LayerConfig{config.DefaultLayerConfig()}}
}

func (rt *Runtime) Config(ctx context.Context, cmd *cobra.Command) (config.RuntimeConfig, error) {
	if ctx == nil {
		return config.RuntimeConfig{}, ErrRuntimeContextRequired
	}

	globalLayer, err := globalLayerConfig()
	if err != nil {
		return config.RuntimeConfig{}, fmt.Errorf("resolve global config: %w", err)
	}

	localLayer, err := localLayerConfig(ctx)
	if err != nil {
		return config.RuntimeConfig{}, fmt.Errorf("resolve local config: %w", err)
	}

	flagLayer, err := flagLayerConfig(cmd)
	if err != nil {
		return config.RuntimeConfig{}, fmt.Errorf("resolve flag config: %w", err)
	}

	layers := append([]config.LayerConfig(nil), rt.layers...)
	layers = append(layers, globalLayer, localLayer, flagLayer)

	return config.MergeLayerConfigs(layers...), nil
}

func (rt *Runtime) PersistLocalWorktreeLayout(layout wt.WorktreeLayout) error {
	if layout == "" {
		return ErrRuntimeWorktreeLayoutRequired
	}

	err := config.ValidateRuntimeWorktreeLayout(layout)
	if err != nil {
		return fmt.Errorf("validate worktree layout: %w", err)
	}

	workingDirectory, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("resolve working directory: %w", err)
	}

	rootResolver, err := newRootResolver()
	if err != nil {
		return fmt.Errorf("create git root resolver: %w", err)
	}

	worktreeRoot, err := rootResolver.FindWorktreeRoot(context.Background(), workingDirectory)
	if errors.Is(err, git.ErrWorktreeRootNotFound) {
		return ErrPersistLocalConfigOutsideRepository
	}
	if err != nil {
		return fmt.Errorf("resolve worktree root from %q: %w", workingDirectory, err)
	}

	localConfigPath, err := resolvePreferredLocalConfigPath(context.Background(), rootResolver, worktreeRoot)
	if err != nil {
		return fmt.Errorf("resolve local config path: %w", err)
	}

	layerConfig, err := readOptionalLayerConfig(localConfigPath)
	if err != nil {
		return fmt.Errorf("read local config file %q: %w", localConfigPath, err)
	}

	layerConfig.Worktree.Layout = worktreeLayoutPointer(layout)

	output, err := config.RenderLayerConfigTOML(layerConfig)
	if err != nil {
		return fmt.Errorf("render local config file %q: %w", localConfigPath, err)
	}

	err = os.WriteFile(localConfigPath, []byte(output), localConfigFileMode)
	if err != nil {
		return fmt.Errorf("write local config file %q: %w", localConfigPath, err)
	}

	return nil
}

func (rt *Runtime) Logger(cmd *cobra.Command) (wt.Logger, error) {
	runtimeContext := context.Background()
	if cmd != nil && cmd.Context() != nil {
		runtimeContext = cmd.Context()
	}

	runtimeConfig, err := rt.Config(runtimeContext, cmd)
	if err != nil {
		return nil, fmt.Errorf("resolve runtime config: %w", err)
	}

	runtimeLogger, err := buildRuntimeLogger(runtimeConfig)
	if err != nil {
		return nil, fmt.Errorf("build runtime logger: %w", err)
	}

	return runtimeLogger, nil
}

func buildRuntimeLogger(runtimeConfig config.RuntimeConfig) (wt.Logger, error) {
	if !runtimeConfig.Debug.Enabled {
		return logger.NewNoop(), nil
	}

	path, err := logger.DefaultPath()
	if err != nil {
		return nil, fmt.Errorf("resolve debug log path: %w", err)
	}

	fileLogger, err := logger.New(path)
	if err != nil {
		return nil, fmt.Errorf("create debug logger at %q: %w", path, err)
	}

	return fileLogger, nil
}

func buildRuntimeMatcher(runtimeConfig config.RuntimeConfig, runtimeLogger wt.Logger) (match.Matcher, error) {
	strategy := runtimeConfig.Match.Strategy
	if err := config.ValidateRuntimeMatchStrategy(strategy); err != nil {
		return nil, fmt.Errorf("validate runtime match strategy: %w", err)
	}

	switch strategy {
	case config.MatchStrategyExact:
		exactMatcher, err := match.NewExactMatcher(match.ExactMatcherDeps{Logger: runtimeLogger})
		if err != nil {
			return nil, fmt.Errorf("create exact matcher: %w", err)
		}

		return exactMatcher, nil
	case config.MatchStrategyFuzzy:
		fuzzyMatcher, err := match.NewFuzzyMatcher(match.FuzzyMatcherDeps{Logger: runtimeLogger})
		if err != nil {
			return nil, fmt.Errorf("create fuzzy matcher: %w", err)
		}

		return fuzzyMatcher, nil
	case config.MatchStrategyHybrid:
		exactMatcher, err := match.NewExactMatcher(match.ExactMatcherDeps{Logger: runtimeLogger})
		if err != nil {
			return nil, fmt.Errorf("create exact matcher: %w", err)
		}

		fuzzyMatcher, err := match.NewFuzzyMatcher(match.FuzzyMatcherDeps{Logger: runtimeLogger})
		if err != nil {
			return nil, fmt.Errorf("create fuzzy matcher: %w", err)
		}

		hybridMatcher, err := match.NewHybridMatcher(match.HybridMatcherDeps{
			Matchers: []match.Matcher{exactMatcher, fuzzyMatcher},
			Logger:   runtimeLogger,
		})
		if err != nil {
			return nil, fmt.Errorf("create hybrid matcher: %w", err)
		}

		return hybridMatcher, nil
	}

	return nil, fmt.Errorf("%w %q", ErrUnsupportedRuntimeMatchStrategy, strategy)
}

func globalLayerConfig() (config.LayerConfig, error) {
	globalConfigPath, ok := resolveGlobalConfigPath()
	if !ok {
		return config.LayerConfig{}, nil
	}

	return readOptionalLayerConfig(globalConfigPath)
}

func resolveGlobalConfigPath() (string, bool) {
	xdgConfigHome := os.Getenv(xdgConfigHomeEnvironmentName)
	if xdgConfigHome != "" {
		return filepath.Join(xdgConfigHome, globalConfigDirectoryName, globalConfigFileName), true
	}

	homeDirectory := os.Getenv(homeEnvironmentName)
	if homeDirectory == "" {
		return "", false
	}

	return filepath.Join(homeDirectory, homeConfigDirectoryName, globalConfigDirectoryName, globalConfigFileName), true
}

func localLayerConfig(ctx context.Context) (config.LayerConfig, error) {
	workingDirectory, err := os.Getwd()
	if err != nil {
		return config.LayerConfig{}, fmt.Errorf("resolve working directory: %w", err)
	}

	rootResolver, err := newRootResolver()
	if err != nil {
		return config.LayerConfig{}, fmt.Errorf("create git root resolver: %w", err)
	}

	worktreeRoot, err := rootResolver.FindWorktreeRoot(ctx, workingDirectory)
	if errors.Is(err, git.ErrWorktreeRootNotFound) {
		return config.LayerConfig{}, nil
	}
	if err != nil {
		return config.LayerConfig{}, fmt.Errorf("resolve worktree root from %q: %w", workingDirectory, err)
	}

	localConfigPath, err := resolvePreferredLocalConfigPath(ctx, rootResolver, worktreeRoot)
	if err != nil {
		return config.LayerConfig{}, fmt.Errorf("resolve local config path: %w", err)
	}

	return readOptionalLayerConfig(localConfigPath)
}

func newRootResolver() (*git.RootResolver, error) {
	rootResolverRunner := &git.ExecRunner{Env: append(os.Environ(), "LC_ALL=C")}
	rootResolver, err := git.NewRootResolver(git.RootResolverDeps{Runner: rootResolverRunner})
	if err != nil {
		return nil, fmt.Errorf("create git root resolver: %w", err)
	}

	return rootResolver, nil
}

func resolvePreferredLocalConfigPath(ctx context.Context, rootResolver *git.RootResolver, worktreeRoot string) (string, error) {
	localConfigPath := filepath.Join(worktreeRoot, localConfigFileName)
	localConfigExists, err := pathExists(localConfigPath)
	if err != nil {
		return "", fmt.Errorf("inspect local config file %q: %w", localConfigPath, err)
	}
	if localConfigExists {
		return localConfigPath, nil
	}

	primaryWorktreeRoot, err := rootResolver.FindPrimaryWorktreeRoot(ctx, worktreeRoot)
	if err == nil && primaryWorktreeRoot != worktreeRoot {
		return filepath.Join(primaryWorktreeRoot, localConfigFileName), nil
	}

	return localConfigPath, nil
}

func readOptionalLayerConfig(path string) (config.LayerConfig, error) {
	// #nosec G304 -- config path is resolved by trusted discovery logic.
	fileContent, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return config.LayerConfig{}, nil
	}
	if err != nil {
		return config.LayerConfig{}, fmt.Errorf("read config file %q: %w", path, err)
	}

	layerConfig, err := config.ParseLayerConfigTOML(fileContent)
	if err != nil {
		return config.LayerConfig{}, fmt.Errorf("decode config file %q: %w", path, err)
	}

	return layerConfig, nil
}

func flagLayerConfig(cmd *cobra.Command) (config.LayerConfig, error) {
	if cmd == nil {
		return config.LayerConfig{}, nil
	}

	flags := cmd.Flags()
	flagLayer := config.LayerConfig{}

	if flags.Changed(debugFlagName) {
		debugEnabled, err := flags.GetBool(debugFlagName)
		if err != nil {
			return config.LayerConfig{}, fmt.Errorf("read %q flag: %w", debugFlagName, err)
		}

		flagLayer.Debug.Enabled = boolPointer(debugEnabled)
	}

	if flags.Changed(matchStrategyFlagName) {
		strategyInput, err := flags.GetString(matchStrategyFlagName)
		if err != nil {
			return config.LayerConfig{}, fmt.Errorf("read %q flag: %w", matchStrategyFlagName, err)
		}

		strategy, err := config.ParseMatchStrategy(strategyInput)
		if err != nil {
			return config.LayerConfig{}, fmt.Errorf("parse %q flag: %w", matchStrategyFlagName, err)
		}

		flagLayer.Match.Strategy = matchStrategyPointer(strategy)
	}

	return flagLayer, nil
}

func pathExists(path string) (bool, error) {
	_, err := os.Stat(path)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}

	return false, fmt.Errorf("stat path %q: %w", path, err)
}

func boolPointer(value bool) *bool {
	return &value
}

func matchStrategyPointer(value config.MatchStrategy) *config.MatchStrategy {
	return &value
}

func worktreeLayoutPointer(value wt.WorktreeLayout) *wt.WorktreeLayout {
	return &value
}
