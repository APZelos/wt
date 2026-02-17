package config_test

import (
	"testing"

	"github.com/apzelos/zw/internal/config"
	"github.com/stretchr/testify/assert"
)

func Test_DefaultLayerConfig(t *testing.T) {
	t.Run("should default debug setting to disabled", func(t *testing.T) {
		layerConfig := config.DefaultLayerConfig()

		if assert.NotNil(t, layerConfig.Debug.Enabled) {
			assert.False(t, *layerConfig.Debug.Enabled)
		}
	})

	t.Run("should default matching strategy to hybrid", func(t *testing.T) {
		layerConfig := config.DefaultLayerConfig()

		if assert.NotNil(t, layerConfig.Matching.Strategy) {
			assert.Equal(t, config.MatchStrategyHybrid, *layerConfig.Matching.Strategy)
		}
	})
}

func Test_MergeLayerConfigs(t *testing.T) {
	t.Run("should keep lower-priority value when higher-priority layer does not set debug", func(t *testing.T) {
		runtimeConfig := config.MergeLayerConfigs(
			config.LayerConfig{Debug: config.DebugLayerConfig{Enabled: boolPointer(true)}},
			config.LayerConfig{},
		)

		assert.True(t, runtimeConfig.Debug.Enabled)
	})

	t.Run("should apply last non-nil debug value across layers", func(t *testing.T) {
		runtimeConfig := config.MergeLayerConfigs(
			config.LayerConfig{Debug: config.DebugLayerConfig{Enabled: boolPointer(false)}},
			config.LayerConfig{},
			config.LayerConfig{Debug: config.DebugLayerConfig{Enabled: boolPointer(true)}},
			config.LayerConfig{Debug: config.DebugLayerConfig{Enabled: boolPointer(false)}},
		)

		assert.False(t, runtimeConfig.Debug.Enabled)
	})

	t.Run("should keep lower-priority match strategy when higher-priority layer does not set it", func(t *testing.T) {
		runtimeConfig := config.MergeLayerConfigs(
			config.LayerConfig{Matching: config.MatchingLayerConfig{Strategy: matchStrategyPointer(config.MatchStrategyFuzzy)}},
			config.LayerConfig{},
		)

		assert.Equal(t, config.MatchStrategyFuzzy, runtimeConfig.Matching.Strategy)
	})

	t.Run("should apply last non-nil match strategy across layers", func(t *testing.T) {
		runtimeConfig := config.MergeLayerConfigs(
			config.LayerConfig{Matching: config.MatchingLayerConfig{Strategy: matchStrategyPointer(config.MatchStrategyHybrid)}},
			config.LayerConfig{},
			config.LayerConfig{Matching: config.MatchingLayerConfig{Strategy: matchStrategyPointer(config.MatchStrategyFuzzy)}},
			config.LayerConfig{Matching: config.MatchingLayerConfig{Strategy: matchStrategyPointer(config.MatchStrategyExact)}},
		)

		assert.Equal(t, config.MatchStrategyExact, runtimeConfig.Matching.Strategy)
	})
}

func Test_ParseMatchStrategy(t *testing.T) {
	t.Run("should parse exact strategy", func(t *testing.T) {
		strategy, err := config.ParseMatchStrategy("exact")

		assert.NoError(t, err)
		assert.Equal(t, config.MatchStrategyExact, strategy)
	})

	t.Run("should normalize strategy input", func(t *testing.T) {
		strategy, err := config.ParseMatchStrategy("  HyBrId  ")

		assert.NoError(t, err)
		assert.Equal(t, config.MatchStrategyHybrid, strategy)
	})

	t.Run("should return error when strategy is invalid", func(t *testing.T) {
		_, err := config.ParseMatchStrategy("unknown")

		assert.Error(t, err)
		assert.ErrorContains(t, err, "invalid match strategy")
		assert.ErrorContains(t, err, "supported: exact, hybrid, fuzzy")
	})
}

func boolPointer(value bool) *bool {
	return &value
}

func matchStrategyPointer(value config.MatchStrategy) *config.MatchStrategy {
	return &value
}
