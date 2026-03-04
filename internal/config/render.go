package config

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/apzelos/wt"
	toml "github.com/pelletier/go-toml/v2"
)

func RenderRuntimeConfigTOML(runtimeConfig RuntimeConfig) (string, error) {
	err := ValidateRuntimeMatchStrategy(runtimeConfig.Match.Strategy)
	if err != nil {
		return "", fmt.Errorf("validate runtime match strategy: %w", err)
	}

	err = ValidateRuntimeWorktreeLayout(runtimeConfig.Worktree.Layout)
	if err != nil {
		return "", fmt.Errorf("validate runtime worktree layout: %w", err)
	}

	publicConfig := runtimeConfigPublicView{
		Debug: debugRuntimeConfigPublicView{Enabled: runtimeConfig.Debug.Enabled},
		Match: matchRuntimeConfigPublicView{Strategy: runtimeConfig.Match.Strategy},
	}

	normalizedSiblingFormat := strings.TrimSpace(runtimeConfig.Worktree.SiblingFormat)
	normalizedSubdirDir := strings.TrimSpace(runtimeConfig.Worktree.SubdirDir)
	if runtimeConfig.Worktree.Layout != "" || normalizedSiblingFormat != "" || normalizedSubdirDir != "" || runtimeConfig.Worktree.Slugify {
		publicConfig.Worktree = &worktreeRuntimeConfigPublicView{
			Layout:        runtimeConfig.Worktree.Layout,
			SiblingFormat: normalizedSiblingFormat,
			SubdirDir:     normalizedSubdirDir,
			Slugify:       runtimeConfig.Worktree.Slugify,
		}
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
	Debug    debugRuntimeConfigPublicView     `toml:"debug"`
	Match    matchRuntimeConfigPublicView     `toml:"match"`
	Worktree *worktreeRuntimeConfigPublicView `toml:"worktree,omitempty"`
}

type debugRuntimeConfigPublicView struct {
	Enabled bool `toml:"enabled"`
}

type matchRuntimeConfigPublicView struct {
	Strategy MatchStrategy `toml:"strategy"`
}

type worktreeRuntimeConfigPublicView struct {
	Layout        wt.WorktreeLayout `toml:"layout,omitempty"`
	SiblingFormat string            `toml:"sibling_format,omitempty"`
	SubdirDir     string            `toml:"subdir_dir,omitempty"`
	Slugify       bool              `toml:"slugify,omitempty"`
}
