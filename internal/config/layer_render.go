package config

import (
	"bytes"
	"fmt"

	"github.com/apzelos/zw"
	toml "github.com/pelletier/go-toml/v2"
)

func RenderLayerConfigTOML(layerConfig LayerConfig) (string, error) {
	normalizedLayerConfig, err := normalizeLayerConfig(layerConfig)
	if err != nil {
		return "", fmt.Errorf("normalize layer config: %w", err)
	}

	publicConfig := layerConfigPublicView{}

	if normalizedLayerConfig.Debug.Enabled != nil {
		publicConfig.Debug = &debugLayerConfigPublicView{Enabled: *normalizedLayerConfig.Debug.Enabled}
	}

	if normalizedLayerConfig.Match.Strategy != nil {
		publicConfig.Match = &matchLayerConfigPublicView{Strategy: *normalizedLayerConfig.Match.Strategy}
	}

	if normalizedLayerConfig.Worktree.Layout != nil {
		publicConfig.Worktree = &worktreeLayerConfigPublicView{Layout: *normalizedLayerConfig.Worktree.Layout}
	}

	var output bytes.Buffer
	encoder := toml.NewEncoder(&output)

	err = encoder.Encode(publicConfig)
	if err != nil {
		return "", fmt.Errorf("encode layer config TOML: %w", err)
	}

	return output.String(), nil
}

type layerConfigPublicView struct {
	Debug    *debugLayerConfigPublicView    `toml:"debug,omitempty"`
	Match    *matchLayerConfigPublicView    `toml:"match,omitempty"`
	Worktree *worktreeLayerConfigPublicView `toml:"worktree,omitempty"`
}

type debugLayerConfigPublicView struct {
	Enabled bool `toml:"enabled"`
}

type matchLayerConfigPublicView struct {
	Strategy MatchStrategy `toml:"strategy"`
}

type worktreeLayerConfigPublicView struct {
	Layout zw.WorktreeLayout `toml:"layout"`
}
