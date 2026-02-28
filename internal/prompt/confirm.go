package prompt

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type ConfirmPrompt struct {
	Message    string
	DefaultYes bool
}

var (
	ErrUnexpectedConfirmPromptResult = errors.New("unexpected confirm prompt result")
	ErrConfirmPromptMessageRequired  = errors.New("confirm prompt message is required")
)

func (prompter *Prompter) Confirm(ctx context.Context, promptInput ConfirmPrompt) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, fmt.Errorf("confirm prompt canceled before start: %w", err)
	}

	if !hasInteractivePromptIO(prompter.input, prompter.output) {
		return false, ErrInteractivePromptRequired
	}

	resolvedPrompt, err := resolveConfirmPrompt(promptInput)
	if err != nil {
		return false, err
	}

	promptModel := &confirmPromptModel{
		message:    resolvedPrompt.Message,
		defaultYes: resolvedPrompt.DefaultYes,
		keyMap: confirmPromptKeyMap{
			confirm: key.NewBinding(
				key.WithKeys("enter"),
			),
			yes: key.NewBinding(
				key.WithKeys("y", "Y"),
			),
			no: key.NewBinding(
				key.WithKeys("n", "N"),
			),
			cancel: key.NewBinding(
				key.WithKeys("ctrl+c", "esc"),
			),
		},
	}
	program := tea.NewProgram(promptModel, tea.WithInput(prompter.input), tea.WithOutput(prompter.output))

	result, err := program.Run()
	if err != nil {
		return false, fmt.Errorf("run confirm prompt: %w", err)
	}

	resolvedModel, ok := result.(*confirmPromptModel)
	if !ok {
		return false, ErrUnexpectedConfirmPromptResult
	}

	if resolvedModel.cancelled {
		return false, context.Canceled
	}

	return resolvedModel.confirmed, nil
}

type confirmPromptModel struct {
	message    string
	defaultYes bool
	confirmed  bool
	cancelled  bool
	keyMap     confirmPromptKeyMap
}

type confirmPromptKeyMap struct {
	confirm key.Binding
	yes     key.Binding
	no      key.Binding
	cancel  key.Binding
}

func (model *confirmPromptModel) Init() tea.Cmd {
	return nil
}

func (model *confirmPromptModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	keyMessage, ok := msg.(tea.KeyMsg)
	if !ok {
		return model, nil
	}

	switch {
	case key.Matches(keyMessage, model.keyMap.cancel):
		model.cancelled = true
		return model, tea.Quit
	case key.Matches(keyMessage, model.keyMap.yes):
		model.confirmed = true
		return model, tea.Quit
	case key.Matches(keyMessage, model.keyMap.no):
		model.confirmed = false
		return model, tea.Quit
	case key.Matches(keyMessage, model.keyMap.confirm):
		model.confirmed = model.defaultYes
		return model, tea.Quit
	default:
		return model, nil
	}
}

func (model *confirmPromptModel) View() string {
	question := fmt.Sprintf("%s [Y/n]", model.message)
	if !model.defaultYes {
		question = fmt.Sprintf("%s [y/N]", model.message)
	}

	return lipgloss.NewStyle().Bold(true).Render(question)
}

func resolveConfirmPrompt(promptInput ConfirmPrompt) (ConfirmPrompt, error) {
	promptInput.Message = strings.TrimSpace(promptInput.Message)
	if promptInput.Message == "" {
		return ConfirmPrompt{}, ErrConfirmPromptMessageRequired
	}

	return promptInput, nil
}
