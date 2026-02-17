package config

import (
	"bytes"
	"fmt"

	toml "github.com/pelletier/go-toml/v2"
)

func RenderRuntimeConfigTOML(runtimeConfig RuntimeConfig) (string, error) {
	effectiveStrategy := EffectiveMatchStrategy(runtimeConfig.Matching.Strategy)

	publicConfig := runtimeConfigPublicView{
		Debug:    debugRuntimeConfigPublicView{Enabled: runtimeConfig.Debug.Enabled},
		Matching: matchingRuntimeConfigPublicView{Strategy: effectiveStrategy},
	}

	var output bytes.Buffer
	encoder := toml.NewEncoder(&output)

	err := encoder.Encode(publicConfig)
	if err != nil {
		return "", fmt.Errorf("encode runtime config TOML: %w", err)
	}

	return output.String(), nil
}

type runtimeConfigPublicView struct {
	Debug    debugRuntimeConfigPublicView    `toml:"debug"`
	Matching matchingRuntimeConfigPublicView `toml:"matching"`
}

type debugRuntimeConfigPublicView struct {
	Enabled bool `toml:"enabled"`
}

type matchingRuntimeConfigPublicView struct {
	Strategy MatchStrategy `toml:"strategy"`
}
