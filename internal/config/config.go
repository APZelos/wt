package config

import (
	"errors"
	"fmt"
	"strings"
)

type RuntimeConfig struct {
	Debug DebugConfig
	Match MatchConfig
}

type DebugConfig struct {
	Enabled bool
}

type MatchConfig struct {
	Strategy MatchStrategy
}

type MatchStrategy string

const (
	MatchStrategyExact  MatchStrategy = "exact"
	MatchStrategyHybrid MatchStrategy = "hybrid"
	MatchStrategyFuzzy  MatchStrategy = "fuzzy"
)

type LayerConfig struct {
	Debug DebugLayerConfig `toml:"debug"`
	Match MatchLayerConfig `toml:"match"`
}

type DebugLayerConfig struct {
	Enabled *bool `toml:"enabled"`
}

type MatchLayerConfig struct {
	Strategy *MatchStrategy `toml:"strategy"`
}

func ParseMatchStrategy(input string) (MatchStrategy, error) {
	normalizedInput := strings.ToLower(strings.TrimSpace(input))

	switch MatchStrategy(normalizedInput) {
	case MatchStrategyExact, MatchStrategyHybrid, MatchStrategyFuzzy:
		return MatchStrategy(normalizedInput), nil
	default:
		return "", fmt.Errorf("invalid match strategy %q (supported: exact, hybrid, fuzzy)", input)
	}
}

func ValidateRuntimeMatchStrategy(strategy MatchStrategy) error {
	if strategy == "" {
		return errors.New("unresolved runtime match strategy")
	}

	switch strategy {
	case MatchStrategyExact, MatchStrategyHybrid, MatchStrategyFuzzy:
		return nil
	default:
		return fmt.Errorf("unsupported runtime match strategy %q", strategy)
	}
}

func DefaultLayerConfig() LayerConfig {
	debugDisabled := false
	defaultStrategy := MatchStrategyHybrid

	return LayerConfig{
		Debug: DebugLayerConfig{Enabled: &debugDisabled},
		Match: MatchLayerConfig{Strategy: &defaultStrategy},
	}
}

func MergeLayerConfigs(layers ...LayerConfig) RuntimeConfig {
	runtimeConfig := RuntimeConfig{}

	for _, layer := range layers {
		if layer.Debug.Enabled != nil {
			runtimeConfig.Debug.Enabled = *layer.Debug.Enabled
		}

		if layer.Match.Strategy != nil {
			runtimeConfig.Match.Strategy = *layer.Match.Strategy
		}
	}

	return runtimeConfig
}

func normalizeLayerConfig(layerConfig LayerConfig) (LayerConfig, error) {
	if layerConfig.Match.Strategy == nil {
		return layerConfig, nil
	}

	normalizedStrategy, err := ParseMatchStrategy(string(*layerConfig.Match.Strategy))
	if err != nil {
		return LayerConfig{}, err
	}

	layerConfig.Match.Strategy = matchStrategyPointer(normalizedStrategy)

	return layerConfig, nil
}

func matchStrategyPointer(value MatchStrategy) *MatchStrategy {
	return &value
}
