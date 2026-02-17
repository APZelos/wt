package config_test

import (
	"testing"

	"github.com/apzelos/zw/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_ParseLayerConfigTOML(t *testing.T) {
	t.Run("should decode known TOML fields into a layer config", func(t *testing.T) {
		layerConfig, err := config.ParseLayerConfigTOML([]byte("[debug]\nenabled = true\n\n[matching]\nstrategy = \"fuzzy\"\n"))

		require.NoError(t, err)
		if assert.NotNil(t, layerConfig.Debug.Enabled) {
			assert.True(t, *layerConfig.Debug.Enabled)
		}
		if assert.NotNil(t, layerConfig.Matching.Strategy) {
			assert.Equal(t, config.MatchStrategyFuzzy, *layerConfig.Matching.Strategy)
		}
	})

	t.Run("should normalize matching strategy values", func(t *testing.T) {
		layerConfig, err := config.ParseLayerConfigTOML([]byte("[matching]\nstrategy = \" HyBrId \"\n"))

		require.NoError(t, err)
		if assert.NotNil(t, layerConfig.Matching.Strategy) {
			assert.Equal(t, config.MatchStrategyHybrid, *layerConfig.Matching.Strategy)
		}
	})

	t.Run("should return error when TOML contains unknown keys", func(t *testing.T) {
		_, err := config.ParseLayerConfigTOML([]byte("[debug]\nunknown = true\n"))

		require.Error(t, err)
		assert.ErrorContains(t, err, "strict mode")
	})

	t.Run("should return error when TOML field type mismatches schema", func(t *testing.T) {
		_, err := config.ParseLayerConfigTOML([]byte("[debug]\nenabled = \"yes\"\n"))

		require.Error(t, err)
		assert.ErrorContains(t, err, "cannot decode")
	})

	t.Run("should return error when matching strategy is invalid", func(t *testing.T) {
		_, err := config.ParseLayerConfigTOML([]byte("[matching]\nstrategy = \"unknown\"\n"))

		require.Error(t, err)
		assert.ErrorContains(t, err, "invalid match strategy")
		assert.ErrorContains(t, err, "supported: exact, hybrid, fuzzy")
	})

	t.Run("should return unset values when TOML is empty", func(t *testing.T) {
		layerConfig, err := config.ParseLayerConfigTOML([]byte{})

		require.NoError(t, err)
		assert.Nil(t, layerConfig.Debug.Enabled)
		assert.Nil(t, layerConfig.Matching.Strategy)
	})
}
