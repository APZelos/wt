package config

import (
	"errors"
	"fmt"
	"strings"

	"github.com/apzelos/wt"
)

type RuntimeConfig struct {
	Debug    DebugConfig
	Match    MatchConfig
	Worktree WorktreeConfig
}

type DebugConfig struct {
	Enabled bool
}

type MatchConfig struct {
	Strategy MatchStrategy
}

type WorktreeConfig struct {
	Layout wt.WorktreeLayout
}

type MatchStrategy string

const (
	MatchStrategyExact  MatchStrategy = "exact"
	MatchStrategyHybrid MatchStrategy = "hybrid"
	MatchStrategyFuzzy  MatchStrategy = "fuzzy"
)

type LayerConfig struct {
	Debug    DebugLayerConfig    `toml:"debug"`
	Match    MatchLayerConfig    `toml:"match"`
	Worktree WorktreeLayerConfig `toml:"worktree"`
}

type DebugLayerConfig struct {
	Enabled *bool `toml:"enabled"`
}

type MatchLayerConfig struct {
	Strategy *MatchStrategy `toml:"strategy"`
}

type WorktreeLayerConfig struct {
	Layout *wt.WorktreeLayout `toml:"layout"`
}

var (
	ErrInvalidMatchStrategy             = errors.New("invalid match strategy")
	ErrInvalidWorktreeLayout            = errors.New("invalid worktree layout")
	ErrUnresolvedRuntimeMatchStrategy   = errors.New("unresolved runtime match strategy")
	ErrUnsupportedRuntimeMatchStrategy  = errors.New("unsupported runtime match strategy")
	ErrUnsupportedRuntimeWorktreeLayout = errors.New("unsupported runtime worktree layout")
)

func ParseMatchStrategy(input string) (MatchStrategy, error) {
	normalizedInput := strings.ToLower(strings.TrimSpace(input))

	switch MatchStrategy(normalizedInput) {
	case MatchStrategyExact, MatchStrategyHybrid, MatchStrategyFuzzy:
		return MatchStrategy(normalizedInput), nil
	default:
		return "", fmt.Errorf("%w %q (supported: exact, hybrid, fuzzy)", ErrInvalidMatchStrategy, input)
	}
}

func ParseWorktreeLayout(input string) (wt.WorktreeLayout, error) {
	normalizedInput := strings.ToLower(strings.TrimSpace(input))

	switch wt.WorktreeLayout(normalizedInput) {
	case wt.WorktreeLayoutSibling, wt.WorktreeLayoutSubdir:
		return wt.WorktreeLayout(normalizedInput), nil
	default:
		return "", fmt.Errorf("%w %q (supported: sibling, subdir)", ErrInvalidWorktreeLayout, input)
	}
}

func ValidateRuntimeMatchStrategy(strategy MatchStrategy) error {
	if strategy == "" {
		return ErrUnresolvedRuntimeMatchStrategy
	}

	switch strategy {
	case MatchStrategyExact, MatchStrategyHybrid, MatchStrategyFuzzy:
		return nil
	default:
		return fmt.Errorf("%w %q", ErrUnsupportedRuntimeMatchStrategy, strategy)
	}
}

func ValidateRuntimeWorktreeLayout(layout wt.WorktreeLayout) error {
	if layout == "" {
		return nil
	}

	switch layout {
	case wt.WorktreeLayoutSibling, wt.WorktreeLayoutSubdir:
		return nil
	default:
		return fmt.Errorf("%w %q", ErrUnsupportedRuntimeWorktreeLayout, layout)
	}
}

func DefaultLayerConfig() LayerConfig {
	debugDisabled := false
	defaultStrategy := MatchStrategyHybrid

	return LayerConfig{
		Debug: DebugLayerConfig{Enabled: &debugDisabled},
		Match: MatchLayerConfig{Strategy: &defaultStrategy},
	}
}

func MergeLayerConfigs(layers ...LayerConfig) RuntimeConfig {
	runtimeConfig := RuntimeConfig{}

	for _, layer := range layers {
		if layer.Debug.Enabled != nil {
			runtimeConfig.Debug.Enabled = *layer.Debug.Enabled
		}

		if layer.Match.Strategy != nil {
			runtimeConfig.Match.Strategy = *layer.Match.Strategy
		}

		if layer.Worktree.Layout != nil {
			runtimeConfig.Worktree.Layout = *layer.Worktree.Layout
		}
	}

	return runtimeConfig
}

func normalizeLayerConfig(layerConfig LayerConfig) (LayerConfig, error) {
	if layerConfig.Match.Strategy != nil {
		normalizedStrategy, err := ParseMatchStrategy(string(*layerConfig.Match.Strategy))
		if err != nil {
			return LayerConfig{}, err
		}

		layerConfig.Match.Strategy = matchStrategyPointer(normalizedStrategy)
	}

	if layerConfig.Worktree.Layout != nil {
		normalizedLayout, err := ParseWorktreeLayout(string(*layerConfig.Worktree.Layout))
		if err != nil {
			return LayerConfig{}, err
		}

		layerConfig.Worktree.Layout = worktreeLayoutPointer(normalizedLayout)
	}

	return layerConfig, nil
}

func matchStrategyPointer(value MatchStrategy) *MatchStrategy {
	return &value
}

func worktreeLayoutPointer(value wt.WorktreeLayout) *wt.WorktreeLayout {
	return &value
}
