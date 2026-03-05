package prompt

import (
	"bytes"
	"regexp"
	"testing"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_New(t *testing.T) {
	t.Run("should return constructor error when input is missing", func(t *testing.T) {
		prompter, err := New(Deps{Output: &bytes.Buffer{}})

		require.Error(t, err)
		assert.ErrorIs(t, err, ErrPromptInputRequired)
		assert.Nil(t, prompter)
	})

	t.Run("should return constructor error when output is missing", func(t *testing.T) {
		prompter, err := New(Deps{Input: bytes.NewBufferString("")})

		require.Error(t, err)
		assert.ErrorIs(t, err, ErrPromptOutputRequired)
		assert.Nil(t, prompter)
	})
}

func Test_Prompter_Confirm(t *testing.T) {
	t.Run("should return error when prompt io is not interactive", func(t *testing.T) {
		prompter, err := New(Deps{Input: bytes.NewBufferString("y\n"), Output: &bytes.Buffer{}})
		require.NoError(t, err)

		confirmed, err := prompter.Confirm(t.Context(), ConfirmPrompt{Message: "Create worktree?", DefaultYes: true})

		require.Error(t, err)
		assert.ErrorIs(t, err, ErrInteractivePromptRequired)
		assert.False(t, confirmed)
	})
}

func Test_Prompter_SelectOne(t *testing.T) {
	t.Run("should return error when prompt io is not interactive", func(t *testing.T) {
		prompter, err := New(Deps{Input: bytes.NewBufferString("1\n"), Output: &bytes.Buffer{}})
		require.NoError(t, err)

		selectedValue, err := prompter.SelectOne(t.Context(), SelectOnePrompt{
			Title: "Choose layout:",
			Options: []SelectOneOption{
				{Value: "sibling", Label: "sibling"},
				{Value: "subdir", Label: "subdir"},
			},
		})

		require.Error(t, err)
		assert.ErrorIs(t, err, ErrInteractivePromptRequired)
		assert.Empty(t, selectedValue)
	})
}

func Test_Prompter_TextInput(t *testing.T) {
	t.Run("should return error when prompt io is not interactive", func(t *testing.T) {
		prompter, err := New(Deps{Input: bytes.NewBufferString("value\n"), Output: &bytes.Buffer{}})
		require.NoError(t, err)

		value, err := prompter.TextInput(t.Context(), TextInputPrompt{
			Message:      "Worktree name",
			DefaultValue: "feature/login",
			Required:     true,
		})

		require.Error(t, err)
		assert.ErrorIs(t, err, ErrInteractivePromptRequired)
		assert.Empty(t, value)
	})
}

func Test_resolveConfirmPrompt(t *testing.T) {
	t.Run("should return error when message is empty", func(t *testing.T) {
		resolvedPrompt, err := resolveConfirmPrompt(ConfirmPrompt{Message: "   "})

		require.Error(t, err)
		assert.ErrorIs(t, err, ErrConfirmPromptMessageRequired)
		assert.Equal(t, ConfirmPrompt{}, resolvedPrompt)
	})

	t.Run("should normalize message by trimming spaces", func(t *testing.T) {
		resolvedPrompt, err := resolveConfirmPrompt(ConfirmPrompt{Message: "  Create worktree?  ", DefaultYes: true})

		require.NoError(t, err)
		assert.Equal(t, ConfirmPrompt{Message: "Create worktree?", DefaultYes: true}, resolvedPrompt)
	})
}

func Test_resolveSelectOnePrompt(t *testing.T) {
	t.Run("should return error when options are missing", func(t *testing.T) {
		resolvedPrompt, err := resolveSelectOnePrompt(SelectOnePrompt{Title: "Choose:"})

		require.Error(t, err)
		assert.ErrorIs(t, err, ErrSelectOnePromptOptionsRequired)
		assert.Equal(t, SelectOnePrompt{}, resolvedPrompt)
	})

	t.Run("should return error when option value is empty", func(t *testing.T) {
		resolvedPrompt, err := resolveSelectOnePrompt(SelectOnePrompt{
			Options: []SelectOneOption{{Value: "   ", Label: "empty"}},
		})

		require.Error(t, err)
		assert.ErrorIs(t, err, ErrSelectOnePromptOption)
		assert.ErrorContains(t, err, "select-one prompt option #1 value is required")
		assert.Equal(t, SelectOnePrompt{}, resolvedPrompt)
	})

	t.Run("should default title and controls hints when missing", func(t *testing.T) {
		resolvedPrompt, err := resolveSelectOnePrompt(SelectOnePrompt{
			Options: []SelectOneOption{{Value: "sibling", Label: ""}},
		})

		require.NoError(t, err)
		assert.Equal(t, defaultSelectOneTitle, resolvedPrompt.Title)
		assert.Equal(t, defaultSelectOneHelpHint, resolvedPrompt.HelpHint)
		assert.Equal(t, defaultSelectOneExpandedHelp, resolvedPrompt.ExpandedHelp)
		assert.Equal(t, []SelectOneOption{{Value: "sibling", Label: "sibling"}}, resolvedPrompt.Options)
	})

	t.Run("should trim and preserve provided prompt fields", func(t *testing.T) {
		resolvedPrompt, err := resolveSelectOnePrompt(SelectOnePrompt{
			Title:        "  Choose layout:  ",
			HelpHint:     "  ? for controls  ",
			ExpandedHelp: "  full help  ",
			Options: []SelectOneOption{{
				Value: "  sibling  ",
				Label: "  sibling dir  ",
			}},
		})

		require.NoError(t, err)
		assert.Equal(t, SelectOnePrompt{
			Title:        "Choose layout:",
			HelpHint:     "? for controls",
			ExpandedHelp: "full help",
			Options:      []SelectOneOption{{Value: "sibling", Label: "sibling dir"}},
		}, resolvedPrompt)
	})
}

func Test_resolveTextInputPrompt(t *testing.T) {
	t.Run("should return error when message is empty", func(t *testing.T) {
		resolvedPrompt, err := resolveTextInputPrompt(TextInputPrompt{Message: "   "})

		require.Error(t, err)
		assert.ErrorIs(t, err, ErrTextInputPromptMessageRequired)
		assert.Equal(t, TextInputPrompt{}, resolvedPrompt)
	})

	t.Run("should normalize message and default value by trimming spaces", func(t *testing.T) {
		resolvedPrompt, err := resolveTextInputPrompt(TextInputPrompt{
			Message:      "  Worktree name  ",
			DefaultValue: "  feature/login  ",
			Required:     true,
		})

		require.NoError(t, err)
		assert.Equal(t, TextInputPrompt{
			Message:      "Worktree name",
			DefaultValue: "feature/login",
			Required:     true,
		}, resolvedPrompt)
	})
}

func Test_nextOptionIndex(t *testing.T) {
	t.Run("should return first option when current selection is unset", func(t *testing.T) {
		index := nextOptionIndex(-1, 2)

		assert.Equal(t, 0, index)
	})

	t.Run("should wrap to first option when current selection is the last index", func(t *testing.T) {
		index := nextOptionIndex(1, 2)

		assert.Equal(t, 0, index)
	})
}

func Test_previousOptionIndex(t *testing.T) {
	t.Run("should return last option when current selection is unset", func(t *testing.T) {
		index := previousOptionIndex(-1, 2)

		assert.Equal(t, 1, index)
	})

	t.Run("should wrap to last option when current selection is first", func(t *testing.T) {
		index := previousOptionIndex(0, 2)

		assert.Equal(t, 1, index)
	})
}

func Test_confirmPromptModel_Update(t *testing.T) {
	t.Run("should confirm default yes when enter is pressed", func(t *testing.T) {
		model := testConfirmPromptModel(ConfirmPrompt{Message: "Create worktree?", DefaultYes: true})

		_, command := model.Update(tea.KeyMsg{Type: tea.KeyEnter})

		assert.True(t, model.confirmed)
		assert.NotNil(t, command)
	})

	t.Run("should keep confirmation false when default is no and enter is pressed", func(t *testing.T) {
		model := testConfirmPromptModel(ConfirmPrompt{Message: "Create worktree?", DefaultYes: false})

		_, command := model.Update(tea.KeyMsg{Type: tea.KeyEnter})

		assert.False(t, model.confirmed)
		assert.NotNil(t, command)
	})

	t.Run("should cancel prompt when escape is pressed", func(t *testing.T) {
		model := testConfirmPromptModel(ConfirmPrompt{Message: "Create worktree?", DefaultYes: true})

		_, command := model.Update(tea.KeyMsg{Type: tea.KeyEsc})

		assert.True(t, model.cancelled)
		assert.NotNil(t, command)
	})
}

func Test_confirmPromptModel_View(t *testing.T) {
	t.Run("should render yes-default suffix", func(t *testing.T) {
		model := testConfirmPromptModel(ConfirmPrompt{Message: "Create worktree?", DefaultYes: true})

		output := stripANSIEscapeCodes(model.View())

		assert.Contains(t, output, "Create worktree? [Y/n]")
	})

	t.Run("should render no-default suffix", func(t *testing.T) {
		model := testConfirmPromptModel(ConfirmPrompt{Message: "Create worktree?", DefaultYes: false})

		output := stripANSIEscapeCodes(model.View())

		assert.Contains(t, output, "Create worktree? [y/N]")
	})
}

func Test_selectOnePromptModel_Update(t *testing.T) {
	t.Run("should move selection forward with ctrl+n", func(t *testing.T) {
		model := testSelectOnePromptModel(SelectOnePrompt{
			Title: "Choose layout:",
			Options: []SelectOneOption{
				{Value: "sibling", Label: "sibling"},
				{Value: "subdir", Label: "subdir"},
			},
		})

		_, command := model.Update(tea.KeyMsg{Type: tea.KeyCtrlN})

		assert.Equal(t, 0, model.selectedIndex)
		assert.Nil(t, command)
	})

	t.Run("should move selection backward with ctrl+p", func(t *testing.T) {
		model := testSelectOnePromptModel(SelectOnePrompt{
			Title: "Choose layout:",
			Options: []SelectOneOption{
				{Value: "sibling", Label: "sibling"},
				{Value: "subdir", Label: "subdir"},
			},
		})

		_, command := model.Update(tea.KeyMsg{Type: tea.KeyCtrlP})

		assert.Equal(t, 1, model.selectedIndex)
		assert.Nil(t, command)
	})

	t.Run("should toggle controls help when question mark is pressed", func(t *testing.T) {
		model := testSelectOnePromptModel(SelectOnePrompt{
			Title: "Choose layout:",
			Options: []SelectOneOption{
				{Value: "sibling", Label: "sibling"},
				{Value: "subdir", Label: "subdir"},
			},
		})

		_, firstCommand := model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}})
		assert.True(t, model.showHelp)
		assert.Nil(t, firstCommand)

		_, secondCommand := model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}})

		assert.False(t, model.showHelp)
		assert.Nil(t, secondCommand)
	})
}

func Test_selectOnePromptModel_View(t *testing.T) {
	t.Run("should render title and options without blank line after title", func(t *testing.T) {
		model := testSelectOnePromptModel(SelectOnePrompt{
			Title: "Choose layout:",
			Options: []SelectOneOption{
				{Value: "sibling", Label: "sibling"},
				{Value: "subdir", Label: "subdir"},
			},
			HelpHint: defaultSelectOneHelpHint,
		})

		output := stripANSIEscapeCodes(model.View())

		assert.Contains(t, output, "Choose layout:\n  sibling")
		assert.Contains(t, output, "  subdir")
	})

	t.Run("should render selected option with selected indicator", func(t *testing.T) {
		model := testSelectOnePromptModel(SelectOnePrompt{
			Title: "Choose layout:",
			Options: []SelectOneOption{
				{Value: "sibling", Label: "sibling"},
				{Value: "subdir", Label: "subdir"},
			},
			HelpHint: defaultSelectOneHelpHint,
		})
		model.selectedIndex = 1

		output := stripANSIEscapeCodes(model.View())

		assert.Contains(t, output, "> subdir")
	})

	t.Run("should render help hint by default", func(t *testing.T) {
		model := testSelectOnePromptModel(SelectOnePrompt{
			Title: "Choose layout:",
			Options: []SelectOneOption{
				{Value: "sibling", Label: "sibling"},
				{Value: "subdir", Label: "subdir"},
			},
			HelpHint: defaultSelectOneHelpHint,
		})

		output := stripANSIEscapeCodes(model.View())

		assert.Contains(t, output, defaultSelectOneHelpHint)
	})

	t.Run("should render expanded help when help is toggled", func(t *testing.T) {
		model := testSelectOnePromptModel(SelectOnePrompt{
			Title: "Choose layout:",
			Options: []SelectOneOption{
				{Value: "sibling", Label: "sibling"},
				{Value: "subdir", Label: "subdir"},
			},
			HelpHint:     defaultSelectOneHelpHint,
			ExpandedHelp: defaultSelectOneExpandedHelp,
		})
		model.showHelp = true

		output := stripANSIEscapeCodes(model.View())

		assert.Contains(t, output, defaultSelectOneExpandedHelp)
	})
}

func Test_textInputPromptModel_Update(t *testing.T) {
	t.Run("should keep prompt open when required input is empty and enter is pressed", func(t *testing.T) {
		model := testTextInputPromptModel(TextInputPrompt{Message: "Worktree name", Required: true})

		_, command := model.Update(tea.KeyMsg{Type: tea.KeyEnter})

		assert.Equal(t, textInputPromptRequiredMessage, model.validationError)
		assert.Nil(t, command)
	})

	t.Run("should accept default value on enter when required input has default", func(t *testing.T) {
		model := testTextInputPromptModel(TextInputPrompt{Message: "Base branch", DefaultValue: "main", Required: true})

		_, command := model.Update(tea.KeyMsg{Type: tea.KeyEnter})

		assert.Empty(t, model.validationError)
		assert.NotNil(t, command)
	})

	t.Run("should cancel prompt when escape is pressed", func(t *testing.T) {
		model := testTextInputPromptModel(TextInputPrompt{Message: "Base branch", Required: true})

		_, command := model.Update(tea.KeyMsg{Type: tea.KeyEsc})

		assert.True(t, model.cancelled)
		assert.NotNil(t, command)
	})
}

func Test_textInputPromptModel_View(t *testing.T) {
	t.Run("should render message and default input value", func(t *testing.T) {
		model := testTextInputPromptModel(TextInputPrompt{Message: "Base branch", DefaultValue: "main", Required: true})

		output := stripANSIEscapeCodes(model.View())

		assert.Contains(t, output, "Base branch")
		assert.Contains(t, output, "main")
	})

	t.Run("should render validation error when value is required", func(t *testing.T) {
		model := testTextInputPromptModel(TextInputPrompt{Message: "Worktree name", Required: true})
		model.validationError = textInputPromptRequiredMessage

		output := stripANSIEscapeCodes(model.View())

		assert.Contains(t, output, textInputPromptRequiredMessage)
	})
}

func testConfirmPromptModel(promptInput ConfirmPrompt) *confirmPromptModel {
	return &confirmPromptModel{
		message:    promptInput.Message,
		defaultYes: promptInput.DefaultYes,
		keyMap: confirmPromptKeyMap{
			confirm: key.NewBinding(key.WithKeys("enter")),
			yes:     key.NewBinding(key.WithKeys("y", "Y")),
			no:      key.NewBinding(key.WithKeys("n", "N")),
			cancel:  key.NewBinding(key.WithKeys("ctrl+c", "esc")),
		},
	}
}

func testSelectOnePromptModel(promptInput SelectOnePrompt) *selectOnePromptModel {
	options := make([]selectOneOption, 0, len(promptInput.Options))
	for _, option := range promptInput.Options {
		options = append(options, selectOneOption{value: option.Value, label: option.Label})
	}

	return &selectOnePromptModel{
		title:         promptInput.Title,
		helpHint:      promptInput.HelpHint,
		expandedHelp:  promptInput.ExpandedHelp,
		options:       options,
		selectedIndex: -1,
		keyMap: selectOnePromptKeyMap{
			next:    key.NewBinding(key.WithKeys("down", "j", "ctrl+n")),
			prev:    key.NewBinding(key.WithKeys("up", "k", "ctrl+p")),
			confirm: key.NewBinding(key.WithKeys("enter")),
			cancel:  key.NewBinding(key.WithKeys("ctrl+c", "esc")),
			help:    key.NewBinding(key.WithKeys("?")),
		},
	}
}

func testTextInputPromptModel(promptInput TextInputPrompt) *textInputPromptModel {
	inputModel := textinput.New()
	inputModel.Focus()
	inputModel.SetValue(promptInput.DefaultValue)

	return &textInputPromptModel{
		message:  promptInput.Message,
		required: promptInput.Required,
		input:    inputModel,
		keyMap: textInputPromptKeyMap{
			confirm: key.NewBinding(key.WithKeys("enter")),
			cancel:  key.NewBinding(key.WithKeys("ctrl+c", "esc")),
		},
	}
}

func stripANSIEscapeCodes(value string) string {
	ansiEscapePattern := regexp.MustCompile(`\x1b\[[0-9;]*m`)

	return ansiEscapePattern.ReplaceAllString(value, "")
}
