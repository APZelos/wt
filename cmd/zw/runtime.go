package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/apzelos/zw"
	"github.com/apzelos/zw/internal/config"
	"github.com/apzelos/zw/internal/logger"
	"github.com/spf13/cobra"
)

type Runtime struct {
	layers []config.LayerConfig
}

const (
	debugFlagName = "debug"

	localConfigFileName = ".zw.toml"

	globalConfigDirectoryName = "zw"
	globalConfigFileName      = "config.toml"

	xdgConfigHomeEnvironmentName = "XDG_CONFIG_HOME"
	homeEnvironmentName          = "HOME"
	homeConfigDirectoryName      = ".config"

	gitMetadataName = ".git"
)

var errRepositoryRootNotFound = errors.New("repository root not found")

func NewRuntime() *Runtime {
	return &Runtime{layers: []config.LayerConfig{config.DefaultLayerConfig()}}
}

func (rt *Runtime) Config(cmd *cobra.Command) (config.RuntimeConfig, error) {
	globalLayer, err := globalLayerConfig()
	if err != nil {
		return config.RuntimeConfig{}, fmt.Errorf("resolve global config: %w", err)
	}

	localLayer, err := localLayerConfig()
	if err != nil {
		return config.RuntimeConfig{}, fmt.Errorf("resolve local config: %w", err)
	}

	layers := append([]config.LayerConfig(nil), rt.layers...)
	layers = append(layers, globalLayer, localLayer, flagLayerConfig(cmd))

	return config.MergeLayerConfigs(layers...), nil
}

func (rt *Runtime) Logger(cmd *cobra.Command) (zw.Logger, error) {
	runtimeConfig, err := rt.Config(cmd)
	if err != nil {
		return nil, fmt.Errorf("resolve runtime config: %w", err)
	}

	runtimeLogger, err := buildRuntimeLogger(runtimeConfig)
	if err != nil {
		return nil, fmt.Errorf("build runtime logger: %w", err)
	}

	return runtimeLogger, nil
}

func buildRuntimeLogger(runtimeConfig config.RuntimeConfig) (zw.Logger, error) {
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

func localLayerConfig() (config.LayerConfig, error) {
	workingDirectory, err := os.Getwd()
	if err != nil {
		return config.LayerConfig{}, fmt.Errorf("resolve working directory: %w", err)
	}

	repositoryRoot, err := findRepositoryRoot(workingDirectory)
	if errors.Is(err, errRepositoryRootNotFound) {
		return config.LayerConfig{}, nil
	}
	if err != nil {
		return config.LayerConfig{}, err
	}

	localConfigPath := filepath.Join(repositoryRoot, localConfigFileName)

	return readOptionalLayerConfig(localConfigPath)
}

func findRepositoryRoot(startDirectory string) (string, error) {
	currentDirectory := filepath.Clean(startDirectory)

	for {
		gitMetadataPath := filepath.Join(currentDirectory, gitMetadataName)
		_, err := os.Stat(gitMetadataPath)
		if err == nil {
			return currentDirectory, nil
		}
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return "", fmt.Errorf("inspect repository marker %q: %w", gitMetadataPath, err)
		}

		parentDirectory := filepath.Dir(currentDirectory)
		if parentDirectory == currentDirectory {
			return "", errRepositoryRootNotFound
		}

		currentDirectory = parentDirectory
	}
}

func readOptionalLayerConfig(path string) (config.LayerConfig, error) {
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

func flagLayerConfig(cmd *cobra.Command) config.LayerConfig {
	if cmd == nil {
		return config.LayerConfig{}
	}

	flags := cmd.Flags()
	if !flags.Changed(debugFlagName) {
		return config.LayerConfig{}
	}

	debugEnabled, err := flags.GetBool(debugFlagName)
	if err != nil {
		return config.LayerConfig{}
	}

	return config.LayerConfig{
		Debug: config.DebugLayerConfig{Enabled: boolPointer(debugEnabled)},
	}
}

func boolPointer(value bool) *bool {
	return &value
}
