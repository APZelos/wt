package config

import (
	"fmt"
	"strings"
)

type RuntimeConfig struct {
	Debug    DebugConfig
	Matching MatchingConfig
}

type DebugConfig struct {
	Enabled bool
}

type MatchingConfig struct {
	Strategy MatchStrategy
}

type MatchStrategy string

const (
	MatchStrategyExact  MatchStrategy = "exact"
	MatchStrategyHybrid MatchStrategy = "hybrid"
	MatchStrategyFuzzy  MatchStrategy = "fuzzy"
)

type LayerConfig struct {
	Debug    DebugLayerConfig    `toml:"debug"`
	Matching MatchingLayerConfig `toml:"matching"`
}

type DebugLayerConfig struct {
	Enabled *bool `toml:"enabled"`
}

type MatchingLayerConfig struct {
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

func EffectiveMatchStrategy(strategy MatchStrategy) MatchStrategy {
	if strategy == "" {
		return MatchStrategyHybrid
	}

	return strategy
}

func DefaultLayerConfig() LayerConfig {
	debugDisabled := false
	defaultStrategy := MatchStrategyHybrid

	return LayerConfig{
		Debug:    DebugLayerConfig{Enabled: &debugDisabled},
		Matching: MatchingLayerConfig{Strategy: &defaultStrategy},
	}
}

func MergeLayerConfigs(layers ...LayerConfig) RuntimeConfig {
	runtimeConfig := RuntimeConfig{Matching: MatchingConfig{Strategy: MatchStrategyHybrid}}

	for _, layer := range layers {
		if layer.Debug.Enabled != nil {
			runtimeConfig.Debug.Enabled = *layer.Debug.Enabled
		}

		if layer.Matching.Strategy != nil {
			runtimeConfig.Matching.Strategy = *layer.Matching.Strategy
		}
	}

	runtimeConfig.Matching.Strategy = EffectiveMatchStrategy(runtimeConfig.Matching.Strategy)

	return runtimeConfig
}

func normalizeLayerConfig(layerConfig LayerConfig) (LayerConfig, error) {
	if layerConfig.Matching.Strategy == nil {
		return layerConfig, nil
	}

	normalizedStrategy, err := ParseMatchStrategy(string(*layerConfig.Matching.Strategy))
	if err != nil {
		return LayerConfig{}, err
	}

	layerConfig.Matching.Strategy = matchStrategyPointer(normalizedStrategy)

	return layerConfig, nil
}

func matchStrategyPointer(value MatchStrategy) *MatchStrategy {
	return &value
}
