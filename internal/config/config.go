package config

import (
	"errors"
	"fmt"
	"path/filepath"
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
	Layout        wt.WorktreeLayout
	SiblingFormat string
	SubdirDir     string
	Slugify       bool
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
	Layout        *wt.WorktreeLayout `toml:"layout"`
	SiblingFormat *string            `toml:"sibling_format"`
	SubdirDir     *string            `toml:"subdir_dir"`
	Slugify       *bool              `toml:"slugify"`
}

var (
	ErrInvalidMatchStrategy                 = errors.New("invalid match strategy")
	ErrInvalidWorktreeLayout                = errors.New("invalid worktree layout")
	ErrInvalidWorktreeSiblingFormat         = errors.New("invalid worktree sibling format")
	ErrInvalidWorktreeSubdirDir             = errors.New("invalid worktree subdir directory")
	ErrUnsupportedSiblingFormatVariable     = errors.New("unsupported worktree sibling format variable")
	ErrSiblingFormatWorktreeVariableMissing = errors.New(
		"worktree sibling format must include ${WORKTREE}",
	)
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

func ParseWorktreeSiblingFormat(input string) (string, error) {
	normalizedInput := strings.TrimSpace(input)
	if normalizedInput == "" {
		return "", fmt.Errorf("%w %q", ErrInvalidWorktreeSiblingFormat, input)
	}

	worktreeVariablePresent := false

	for index := 0; index < len(normalizedInput); index++ {
		if normalizedInput[index] != '$' {
			continue
		}

		if index+1 >= len(normalizedInput) || normalizedInput[index+1] != '{' {
			continue
		}

		placeholderContentStart := index + len("${")
		placeholderEndOffset := strings.IndexByte(normalizedInput[placeholderContentStart:], '}')
		if placeholderEndOffset < 0 {
			return "", fmt.Errorf("%w %q", ErrInvalidWorktreeSiblingFormat, input)
		}

		placeholderNameStart := placeholderContentStart
		placeholderNameEnd := placeholderNameStart + placeholderEndOffset
		placeholderName := normalizedInput[placeholderNameStart:placeholderNameEnd]
		if placeholderName == "" || strings.Contains(placeholderName, "${") {
			return "", fmt.Errorf("%w %q", ErrInvalidWorktreeSiblingFormat, input)
		}

		switch placeholderName {
		case "REPO":
		case "WORKTREE":
			worktreeVariablePresent = true
		default:
			return "", fmt.Errorf(
				"%w %q (supported: REPO, WORKTREE)",
				ErrUnsupportedSiblingFormatVariable,
				placeholderName,
			)
		}

		index = placeholderNameEnd
	}

	if !worktreeVariablePresent {
		return "", fmt.Errorf("%w %q", ErrSiblingFormatWorktreeVariableMissing, normalizedInput)
	}

	return normalizedInput, nil
}

func ParseWorktreeSubdirDir(input string) (string, error) {
	normalizedInput := strings.TrimSpace(input)
	if normalizedInput == "" {
		return "", fmt.Errorf("%w %q", ErrInvalidWorktreeSubdirDir, input)
	}

	if filepath.IsAbs(normalizedInput) {
		return "", fmt.Errorf("%w %q", ErrInvalidWorktreeSubdirDir, input)
	}

	if normalizedInput == "." || normalizedInput == ".." {
		return "", fmt.Errorf("%w %q", ErrInvalidWorktreeSubdirDir, input)
	}

	if strings.Contains(normalizedInput, "/") || strings.Contains(normalizedInput, "\\") {
		return "", fmt.Errorf("%w %q", ErrInvalidWorktreeSubdirDir, input)
	}

	return normalizedInput, nil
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

		if layer.Worktree.SiblingFormat != nil {
			runtimeConfig.Worktree.SiblingFormat = *layer.Worktree.SiblingFormat
		}

		if layer.Worktree.SubdirDir != nil {
			runtimeConfig.Worktree.SubdirDir = *layer.Worktree.SubdirDir
		}

		if layer.Worktree.Slugify != nil {
			runtimeConfig.Worktree.Slugify = *layer.Worktree.Slugify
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

	if layerConfig.Worktree.SiblingFormat != nil {
		normalizedSiblingFormat, err := ParseWorktreeSiblingFormat(*layerConfig.Worktree.SiblingFormat)
		if err != nil {
			return LayerConfig{}, err
		}

		layerConfig.Worktree.SiblingFormat = stringPointer(normalizedSiblingFormat)
	}

	if layerConfig.Worktree.SubdirDir != nil {
		normalizedSubdirDir, err := ParseWorktreeSubdirDir(*layerConfig.Worktree.SubdirDir)
		if err != nil {
			return LayerConfig{}, err
		}

		layerConfig.Worktree.SubdirDir = stringPointer(normalizedSubdirDir)
	}

	return layerConfig, nil
}

func matchStrategyPointer(value MatchStrategy) *MatchStrategy {
	return &value
}

func worktreeLayoutPointer(value wt.WorktreeLayout) *wt.WorktreeLayout {
	return &value
}

func stringPointer(value string) *string {
	return &value
}
