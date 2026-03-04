package config_test

import (
	"path/filepath"
	"testing"

	"github.com/apzelos/wt"
	"github.com/apzelos/wt/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_DefaultLayerConfig(t *testing.T) {
	t.Run("should default debug setting to disabled", func(t *testing.T) {
		layerConfig := config.DefaultLayerConfig()

		if assert.NotNil(t, layerConfig.Debug.Enabled) {
			assert.False(t, *layerConfig.Debug.Enabled)
		}
	})

	t.Run("should default match strategy to hybrid", func(t *testing.T) {
		layerConfig := config.DefaultLayerConfig()

		if assert.NotNil(t, layerConfig.Match.Strategy) {
			assert.Equal(t, config.MatchStrategyHybrid, *layerConfig.Match.Strategy)
		}
	})

	t.Run("should keep worktree layout unresolved by default", func(t *testing.T) {
		layerConfig := config.DefaultLayerConfig()

		assert.Nil(t, layerConfig.Worktree.Layout)
	})

	t.Run("should keep worktree sibling format unresolved by default", func(t *testing.T) {
		layerConfig := config.DefaultLayerConfig()

		assert.Nil(t, layerConfig.Worktree.SiblingFormat)
	})

	t.Run("should keep worktree subdir directory unresolved by default", func(t *testing.T) {
		layerConfig := config.DefaultLayerConfig()

		assert.Nil(t, layerConfig.Worktree.SubdirDir)
	})

	t.Run("should keep worktree slugify unresolved by default", func(t *testing.T) {
		layerConfig := config.DefaultLayerConfig()

		assert.Nil(t, layerConfig.Worktree.Slugify)
	})
}

func Test_MergeLayerConfigs(t *testing.T) {
	t.Run("should not synthesize match strategy when no layer sets it", func(t *testing.T) {
		runtimeConfig := config.MergeLayerConfigs(
			config.LayerConfig{},
			config.LayerConfig{},
		)

		assert.Empty(t, runtimeConfig.Match.Strategy)
	})

	t.Run("should keep lower-priority value when higher-priority layer does not set debug", func(t *testing.T) {
		runtimeConfig := config.MergeLayerConfigs(
			config.LayerConfig{Debug: config.DebugLayerConfig{Enabled: boolPointer(true)}},
			config.LayerConfig{},
		)

		assert.True(t, runtimeConfig.Debug.Enabled)
	})

	t.Run("should apply last non-nil debug value across layers", func(t *testing.T) {
		runtimeConfig := config.MergeLayerConfigs(
			config.LayerConfig{Debug: config.DebugLayerConfig{Enabled: boolPointer(false)}},
			config.LayerConfig{},
			config.LayerConfig{Debug: config.DebugLayerConfig{Enabled: boolPointer(true)}},
			config.LayerConfig{Debug: config.DebugLayerConfig{Enabled: boolPointer(false)}},
		)

		assert.False(t, runtimeConfig.Debug.Enabled)
	})

	t.Run("should keep lower-priority match strategy when higher-priority layer does not set it", func(t *testing.T) {
		runtimeConfig := config.MergeLayerConfigs(
			config.LayerConfig{Match: config.MatchLayerConfig{Strategy: matchStrategyPointer(config.MatchStrategyFuzzy)}},
			config.LayerConfig{},
		)

		assert.Equal(t, config.MatchStrategyFuzzy, runtimeConfig.Match.Strategy)
	})

	t.Run("should apply last non-nil match strategy across layers", func(t *testing.T) {
		runtimeConfig := config.MergeLayerConfigs(
			config.LayerConfig{Match: config.MatchLayerConfig{Strategy: matchStrategyPointer(config.MatchStrategyHybrid)}},
			config.LayerConfig{},
			config.LayerConfig{Match: config.MatchLayerConfig{Strategy: matchStrategyPointer(config.MatchStrategyFuzzy)}},
			config.LayerConfig{Match: config.MatchLayerConfig{Strategy: matchStrategyPointer(config.MatchStrategyExact)}},
		)

		assert.Equal(t, config.MatchStrategyExact, runtimeConfig.Match.Strategy)
	})

	t.Run("should not synthesize worktree layout when no layer sets it", func(t *testing.T) {
		runtimeConfig := config.MergeLayerConfigs(
			config.LayerConfig{},
			config.LayerConfig{},
		)

		assert.Empty(t, runtimeConfig.Worktree.Layout)
	})

	t.Run("should keep lower-priority worktree layout when higher-priority layer does not set it", func(t *testing.T) {
		runtimeConfig := config.MergeLayerConfigs(
			config.LayerConfig{Worktree: config.WorktreeLayerConfig{Layout: worktreeLayoutPointer(wt.WorktreeLayoutSibling)}},
			config.LayerConfig{},
		)

		assert.Equal(t, wt.WorktreeLayoutSibling, runtimeConfig.Worktree.Layout)
	})

	t.Run("should apply last non-nil worktree layout across layers", func(t *testing.T) {
		runtimeConfig := config.MergeLayerConfigs(
			config.LayerConfig{Worktree: config.WorktreeLayerConfig{Layout: worktreeLayoutPointer(wt.WorktreeLayoutSibling)}},
			config.LayerConfig{},
			config.LayerConfig{Worktree: config.WorktreeLayerConfig{Layout: worktreeLayoutPointer(wt.WorktreeLayoutSubdir)}},
		)

		assert.Equal(t, wt.WorktreeLayoutSubdir, runtimeConfig.Worktree.Layout)
	})

	t.Run("should not synthesize worktree sibling format when no layer sets it", func(t *testing.T) {
		runtimeConfig := config.MergeLayerConfigs(
			config.LayerConfig{},
			config.LayerConfig{},
		)

		assert.Empty(t, runtimeConfig.Worktree.SiblingFormat)
	})

	t.Run("should keep lower-priority worktree sibling format when higher-priority layer does not set it", func(t *testing.T) {
		runtimeConfig := config.MergeLayerConfigs(
			config.LayerConfig{Worktree: config.WorktreeLayerConfig{SiblingFormat: stringPointer("${REPO}-${WORKTREE}")}},
			config.LayerConfig{},
		)

		assert.Equal(t, "${REPO}-${WORKTREE}", runtimeConfig.Worktree.SiblingFormat)
	})

	t.Run("should apply last non-nil worktree sibling format across layers", func(t *testing.T) {
		runtimeConfig := config.MergeLayerConfigs(
			config.LayerConfig{Worktree: config.WorktreeLayerConfig{SiblingFormat: stringPointer("global-${WORKTREE}")}},
			config.LayerConfig{},
			config.LayerConfig{Worktree: config.WorktreeLayerConfig{SiblingFormat: stringPointer("local-${WORKTREE}-from-${REPO}")}},
		)

		assert.Equal(t, "local-${WORKTREE}-from-${REPO}", runtimeConfig.Worktree.SiblingFormat)
	})

	t.Run("should not synthesize worktree subdir directory when no layer sets it", func(t *testing.T) {
		runtimeConfig := config.MergeLayerConfigs(
			config.LayerConfig{},
			config.LayerConfig{},
		)

		assert.Empty(t, runtimeConfig.Worktree.SubdirDir)
	})

	t.Run("should keep lower-priority worktree subdir directory when higher-priority layer does not set it", func(t *testing.T) {
		runtimeConfig := config.MergeLayerConfigs(
			config.LayerConfig{Worktree: config.WorktreeLayerConfig{SubdirDir: stringPointer(".wt")}},
			config.LayerConfig{},
		)

		assert.Equal(t, ".wt", runtimeConfig.Worktree.SubdirDir)
	})

	t.Run("should apply last non-nil worktree subdir directory across layers", func(t *testing.T) {
		runtimeConfig := config.MergeLayerConfigs(
			config.LayerConfig{Worktree: config.WorktreeLayerConfig{SubdirDir: stringPointer(".worktrees")}},
			config.LayerConfig{},
			config.LayerConfig{Worktree: config.WorktreeLayerConfig{SubdirDir: stringPointer("trees")}},
		)

		assert.Equal(t, "trees", runtimeConfig.Worktree.SubdirDir)
	})

	t.Run("should keep worktree slugify false when no layer sets it", func(t *testing.T) {
		runtimeConfig := config.MergeLayerConfigs(
			config.LayerConfig{},
			config.LayerConfig{},
		)

		assert.False(t, runtimeConfig.Worktree.Slugify)
	})

	t.Run("should keep lower-priority worktree slugify when higher-priority layer does not set it", func(t *testing.T) {
		runtimeConfig := config.MergeLayerConfigs(
			config.LayerConfig{Worktree: config.WorktreeLayerConfig{Slugify: boolPointer(true)}},
			config.LayerConfig{},
		)

		assert.True(t, runtimeConfig.Worktree.Slugify)
	})

	t.Run("should apply last non-nil worktree slugify across layers", func(t *testing.T) {
		runtimeConfig := config.MergeLayerConfigs(
			config.LayerConfig{Worktree: config.WorktreeLayerConfig{Slugify: boolPointer(false)}},
			config.LayerConfig{},
			config.LayerConfig{Worktree: config.WorktreeLayerConfig{Slugify: boolPointer(true)}},
		)

		assert.True(t, runtimeConfig.Worktree.Slugify)
	})
}

func Test_ValidateRuntimeMatchStrategy(t *testing.T) {
	t.Run("should accept supported runtime strategies", func(t *testing.T) {
		err := config.ValidateRuntimeMatchStrategy(config.MatchStrategyHybrid)

		assert.NoError(t, err)
	})

	t.Run("should return error when runtime strategy is unresolved", func(t *testing.T) {
		err := config.ValidateRuntimeMatchStrategy("")

		require.Error(t, err)
		assert.ErrorIs(t, err, config.ErrUnresolvedRuntimeMatchStrategy)
	})

	t.Run("should return error when runtime strategy is unsupported", func(t *testing.T) {
		err := config.ValidateRuntimeMatchStrategy(config.MatchStrategy("unsupported"))

		require.Error(t, err)
		assert.ErrorIs(t, err, config.ErrUnsupportedRuntimeMatchStrategy)
	})
}

func Test_ValidateRuntimeWorktreeLayout(t *testing.T) {
	t.Run("should accept supported runtime worktree layout", func(t *testing.T) {
		err := config.ValidateRuntimeWorktreeLayout(wt.WorktreeLayoutSibling)

		assert.NoError(t, err)
	})

	t.Run("should allow unresolved runtime worktree layout", func(t *testing.T) {
		err := config.ValidateRuntimeWorktreeLayout("")

		assert.NoError(t, err)
	})

	t.Run("should return error when runtime worktree layout is unsupported", func(t *testing.T) {
		err := config.ValidateRuntimeWorktreeLayout(wt.WorktreeLayout("unsupported"))

		require.Error(t, err)
		assert.ErrorIs(t, err, config.ErrUnsupportedRuntimeWorktreeLayout)
	})
}

func Test_ParseMatchStrategy(t *testing.T) {
	t.Run("should parse exact strategy", func(t *testing.T) {
		strategy, err := config.ParseMatchStrategy("exact")

		assert.NoError(t, err)
		assert.Equal(t, config.MatchStrategyExact, strategy)
	})

	t.Run("should normalize strategy input", func(t *testing.T) {
		strategy, err := config.ParseMatchStrategy("  HyBrId  ")

		assert.NoError(t, err)
		assert.Equal(t, config.MatchStrategyHybrid, strategy)
	})

	t.Run("should return error when strategy is invalid", func(t *testing.T) {
		_, err := config.ParseMatchStrategy("unknown")

		assert.Error(t, err)
		assert.ErrorIs(t, err, config.ErrInvalidMatchStrategy)
		assert.ErrorContains(t, err, "invalid match strategy")
		assert.ErrorContains(t, err, "supported: exact, hybrid, fuzzy")
	})
}

func Test_ParseWorktreeLayout(t *testing.T) {
	t.Run("should parse sibling worktree layout", func(t *testing.T) {
		layout, err := config.ParseWorktreeLayout("sibling")

		assert.NoError(t, err)
		assert.Equal(t, wt.WorktreeLayoutSibling, layout)
	})

	t.Run("should normalize worktree layout input", func(t *testing.T) {
		layout, err := config.ParseWorktreeLayout("  SuBdIr  ")

		assert.NoError(t, err)
		assert.Equal(t, wt.WorktreeLayoutSubdir, layout)
	})

	t.Run("should return error when worktree layout is invalid", func(t *testing.T) {
		_, err := config.ParseWorktreeLayout("unknown")

		assert.Error(t, err)
		assert.ErrorIs(t, err, config.ErrInvalidWorktreeLayout)
		assert.ErrorContains(t, err, "invalid worktree layout")
		assert.ErrorContains(t, err, "supported: sibling, subdir")
	})
}

func Test_ParseWorktreeSiblingFormat(t *testing.T) {
	t.Run("should parse sibling format with supported placeholders", func(t *testing.T) {
		format, err := config.ParseWorktreeSiblingFormat("${REPO}-${WORKTREE}")

		assert.NoError(t, err)
		assert.Equal(t, "${REPO}-${WORKTREE}", format)
	})

	t.Run("should normalize sibling format input by trimming surrounding whitespace", func(t *testing.T) {
		format, err := config.ParseWorktreeSiblingFormat("  wt-${WORKTREE}-from-${REPO}  ")

		assert.NoError(t, err)
		assert.Equal(t, "wt-${WORKTREE}-from-${REPO}", format)
	})

	t.Run("should return error when sibling format contains unsupported variable", func(t *testing.T) {
		_, err := config.ParseWorktreeSiblingFormat("${REPO}-${FOO}-${WORKTREE}")

		require.Error(t, err)
		assert.ErrorIs(t, err, config.ErrUnsupportedSiblingFormatVariable)
		assert.ErrorContains(t, err, "supported: REPO, WORKTREE")
	})

	t.Run("should return error when sibling format omits WORKTREE variable", func(t *testing.T) {
		_, err := config.ParseWorktreeSiblingFormat("${REPO}-preview")

		require.Error(t, err)
		assert.ErrorIs(t, err, config.ErrSiblingFormatWorktreeVariableMissing)
	})

	t.Run("should return error when sibling format is empty", func(t *testing.T) {
		_, err := config.ParseWorktreeSiblingFormat("   ")

		require.Error(t, err)
		assert.ErrorIs(t, err, config.ErrInvalidWorktreeSiblingFormat)
	})

	t.Run("should return error when sibling format placeholder syntax is malformed", func(t *testing.T) {
		_, err := config.ParseWorktreeSiblingFormat("${REPO-${WORKTREE}")

		require.Error(t, err)
		assert.ErrorIs(t, err, config.ErrInvalidWorktreeSiblingFormat)
	})
}

func Test_ParseWorktreeSubdirDir(t *testing.T) {
	t.Run("should parse worktree subdir directory", func(t *testing.T) {
		directoryName, err := config.ParseWorktreeSubdirDir(".worktrees")

		assert.NoError(t, err)
		assert.Equal(t, ".worktrees", directoryName)
	})

	t.Run("should normalize worktree subdir directory by trimming surrounding whitespace", func(t *testing.T) {
		directoryName, err := config.ParseWorktreeSubdirDir("  .wt  ")

		assert.NoError(t, err)
		assert.Equal(t, ".wt", directoryName)
	})

	t.Run("should return error when worktree subdir directory is empty", func(t *testing.T) {
		_, err := config.ParseWorktreeSubdirDir("   ")

		require.Error(t, err)
		assert.ErrorIs(t, err, config.ErrInvalidWorktreeSubdirDir)
	})

	t.Run("should return error when worktree subdir directory is absolute", func(t *testing.T) {
		absolutePath := filepath.Join(string(filepath.Separator), "tmp", "worktrees")
		_, err := config.ParseWorktreeSubdirDir(absolutePath)

		require.Error(t, err)
		assert.ErrorIs(t, err, config.ErrInvalidWorktreeSubdirDir)
	})

	t.Run("should return error when worktree subdir directory is current directory", func(t *testing.T) {
		_, err := config.ParseWorktreeSubdirDir(".")

		require.Error(t, err)
		assert.ErrorIs(t, err, config.ErrInvalidWorktreeSubdirDir)
	})

	t.Run("should return error when worktree subdir directory is parent directory", func(t *testing.T) {
		_, err := config.ParseWorktreeSubdirDir("..")

		require.Error(t, err)
		assert.ErrorIs(t, err, config.ErrInvalidWorktreeSubdirDir)
	})

	t.Run("should return error when worktree subdir directory contains slash separators", func(t *testing.T) {
		_, err := config.ParseWorktreeSubdirDir("worktrees/nested")

		require.Error(t, err)
		assert.ErrorIs(t, err, config.ErrInvalidWorktreeSubdirDir)
	})

	t.Run("should return error when worktree subdir directory contains backslash separators", func(t *testing.T) {
		_, err := config.ParseWorktreeSubdirDir(`worktrees\\nested`)

		require.Error(t, err)
		assert.ErrorIs(t, err, config.ErrInvalidWorktreeSubdirDir)
	})
}

func boolPointer(value bool) *bool {
	return &value
}

func matchStrategyPointer(value config.MatchStrategy) *config.MatchStrategy {
	return &value
}

func worktreeLayoutPointer(value wt.WorktreeLayout) *wt.WorktreeLayout {
	return &value
}

func stringPointer(value string) *string {
	return &value
}
