package config_test

import (
	"testing"

	"github.com/apzelos/zw/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_RenderRuntimeConfigTOML(t *testing.T) {
	t.Run("should render debug section with disabled state", func(t *testing.T) {
		output, err := config.RenderRuntimeConfigTOML(config.RuntimeConfig{})

		require.NoError(t, err)
		assert.Equal(t, "[debug]\nenabled = false\n", output)
	})

	t.Run("should render debug section with enabled state", func(t *testing.T) {
		runtimeConfig := config.RuntimeConfig{Debug: config.DebugConfig{Enabled: true}}

		output, err := config.RenderRuntimeConfigTOML(runtimeConfig)

		require.NoError(t, err)
		assert.Equal(t, "[debug]\nenabled = true\n", output)
	})

	t.Run("should return deterministic output across calls", func(t *testing.T) {
		runtimeConfig := config.RuntimeConfig{Debug: config.DebugConfig{Enabled: true}}

		firstOutput, firstErr := config.RenderRuntimeConfigTOML(runtimeConfig)
		secondOutput, secondErr := config.RenderRuntimeConfigTOML(runtimeConfig)

		require.NoError(t, firstErr)
		require.NoError(t, secondErr)
		assert.Equal(t, firstOutput, secondOutput)
	})
}
