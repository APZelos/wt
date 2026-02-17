package config

import (
	"bytes"
	"fmt"

	toml "github.com/pelletier/go-toml/v2"
)

func ParseLayerConfigTOML(data []byte) (LayerConfig, error) {
	layerConfig := LayerConfig{}

	decoder := toml.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&layerConfig); err != nil {
		return LayerConfig{}, fmt.Errorf("decode TOML layer config: %w", err)
	}

	normalizedLayerConfig, err := normalizeLayerConfig(layerConfig)
	if err != nil {
		return LayerConfig{}, fmt.Errorf("normalize TOML layer config: %w", err)
	}

	return normalizedLayerConfig, nil
}
