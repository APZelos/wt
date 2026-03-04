package config

import (
	"bytes"
	"fmt"

	"github.com/apzelos/wt"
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

	if normalizedLayerConfig.Worktree.Layout != nil ||
		normalizedLayerConfig.Worktree.SiblingFormat != nil ||
		normalizedLayerConfig.Worktree.SubdirDir != nil ||
		normalizedLayerConfig.Worktree.Slugify != nil {
		worktreePublicConfig := &worktreeLayerConfigPublicView{}

		if normalizedLayerConfig.Worktree.Layout != nil {
			worktreePublicConfig.Layout = *normalizedLayerConfig.Worktree.Layout
		}

		if normalizedLayerConfig.Worktree.SiblingFormat != nil {
			worktreePublicConfig.SiblingFormat = *normalizedLayerConfig.Worktree.SiblingFormat
		}

		if normalizedLayerConfig.Worktree.SubdirDir != nil {
			worktreePublicConfig.SubdirDir = *normalizedLayerConfig.Worktree.SubdirDir
		}

		if normalizedLayerConfig.Worktree.Slugify != nil {
			worktreePublicConfig.Slugify = normalizedLayerConfig.Worktree.Slugify
		}

		publicConfig.Worktree = worktreePublicConfig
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
	Layout        wt.WorktreeLayout `toml:"layout,omitempty"`
	SiblingFormat string            `toml:"sibling_format,omitempty"`
	SubdirDir     string            `toml:"subdir_dir,omitempty"`
	Slugify       *bool             `toml:"slugify,omitempty"`
}
