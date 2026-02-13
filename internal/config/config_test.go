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
}

func boolPointer(value bool) *bool {
	return &value
}
