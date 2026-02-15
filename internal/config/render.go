package config

import (
	"bytes"
	"fmt"

	toml "github.com/pelletier/go-toml/v2"
)

func RenderRuntimeConfigTOML(runtimeConfig RuntimeConfig) (string, error) {
	publicConfig := runtimeConfigPublicView{
		Debug: debugRuntimeConfigPublicView{Enabled: runtimeConfig.Debug.Enabled},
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
	Debug debugRuntimeConfigPublicView `toml:"debug"`
}

type debugRuntimeConfigPublicView struct {
	Enabled bool `toml:"enabled"`
}
