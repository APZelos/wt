package config

type RuntimeConfig struct {
	Debug DebugConfig
}

type DebugConfig struct {
	Enabled bool
}

type LayerConfig struct {
	Debug DebugLayerConfig
}

type DebugLayerConfig struct {
	Enabled *bool
}

func DefaultLayerConfig() LayerConfig {
	debugDisabled := false

	return LayerConfig{
		Debug: DebugLayerConfig{Enabled: &debugDisabled},
	}
}

func MergeLayerConfigs(layers ...LayerConfig) RuntimeConfig {
	runtimeConfig := RuntimeConfig{}

	for _, layer := range layers {
		if layer.Debug.Enabled != nil {
			runtimeConfig.Debug.Enabled = *layer.Debug.Enabled
		}
	}

	return runtimeConfig
}
