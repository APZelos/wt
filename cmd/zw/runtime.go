package main

import (
	"fmt"

	"github.com/apzelos/zw"
	"github.com/apzelos/zw/internal/config"
	"github.com/apzelos/zw/internal/logger"
	"github.com/spf13/cobra"
)

type Runtime struct {
	layers []config.LayerConfig
}

const debugFlagName = "debug"

func NewRuntime() *Runtime {
	return &Runtime{layers: []config.LayerConfig{config.DefaultLayerConfig()}}
}

func (rt *Runtime) Config(cmd *cobra.Command) config.RuntimeConfig {
	resolvedLayers := append([]config.LayerConfig(nil), rt.layers...)
	resolvedLayers = append(resolvedLayers, flagLayerConfig(cmd))

	return config.MergeLayerConfigs(resolvedLayers...)
}

func (rt *Runtime) Logger(cmd *cobra.Command) (zw.Logger, error) {
	runtimeConfig := rt.Config(cmd)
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
