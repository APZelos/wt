package config

import (
	"bytes"
	"fmt"

	toml "github.com/pelletier/go-toml/v2"
)

func RenderRuntimeConfigTOML(runtimeConfig RuntimeConfig) (string, error) {
	err := ValidateRuntimeMatchStrategy(runtimeConfig.Match.Strategy)
	if err != nil {
		return "", fmt.Errorf("validate runtime match strategy: %w", err)
	}

	publicConfig := runtimeConfigPublicView{
		Debug: debugRuntimeConfigPublicView{Enabled: runtimeConfig.Debug.Enabled},
		Match: matchRuntimeConfigPublicView{Strategy: runtimeConfig.Match.Strategy},
	}

	var output bytes.Buffer
	encoder := toml.NewEncoder(&output)

	err = encoder.Encode(publicConfig)
	if err != nil {
		return "", fmt.Errorf("encode runtime config TOML: %w", err)
	}

	return output.String(), nil
}

type runtimeConfigPublicView struct {
	Debug debugRuntimeConfigPublicView `toml:"debug"`
	Match matchRuntimeConfigPublicView `toml:"match"`
}

type debugRuntimeConfigPublicView struct {
	Enabled bool `toml:"enabled"`
}

type matchRuntimeConfigPublicView struct {
	Strategy MatchStrategy `toml:"strategy"`
}
