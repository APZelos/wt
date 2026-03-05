package prompt

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const textInputPromptRequiredMessage = "value is required"

type TextInputPrompt struct {
	Message      string
	DefaultValue string
	Required     bool
}

var (
	ErrUnexpectedTextInputPromptResult = errors.New("unexpected text-input prompt result")
	ErrTextInputPromptMessageRequired  = errors.New("text-input prompt message is required")
	ErrTextInputPromptValueRequired    = errors.New("text-input prompt value is required")
)

func (prompter *Prompter) TextInput(ctx context.Context, promptInput TextInputPrompt) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", fmt.Errorf("text-input prompt canceled before start: %w", err)
	}

	if !hasInteractivePromptIO(prompter.input, prompter.output) {
		return "", ErrInteractivePromptRequired
	}

	resolvedPrompt, err := resolveTextInputPrompt(promptInput)
	if err != nil {
		return "", err
	}

	inputModel := textinput.New()
	inputModel.Focus()
	inputModel.SetValue(resolvedPrompt.DefaultValue)

	promptModel := &textInputPromptModel{
		message:  resolvedPrompt.Message,
		required: resolvedPrompt.Required,
		input:    inputModel,
		keyMap: textInputPromptKeyMap{
			confirm: key.NewBinding(
				key.WithKeys("enter"),
			),
			cancel: key.NewBinding(
				key.WithKeys("ctrl+c", "esc"),
			),
		},
	}
	program := tea.NewProgram(promptModel, tea.WithInput(prompter.input), tea.WithOutput(prompter.output))

	result, err := program.Run()
	if err != nil {
		return "", fmt.Errorf("run text-input prompt: %w", err)
	}

	resolvedModel, ok := result.(*textInputPromptModel)
	if !ok {
		return "", ErrUnexpectedTextInputPromptResult
	}

	if resolvedModel.cancelled {
		return "", context.Canceled
	}

	value := strings.TrimSpace(resolvedModel.input.Value())
	if resolvedModel.required && value == "" {
		return "", ErrTextInputPromptValueRequired
	}

	return value, nil
}

type textInputPromptModel struct {
	message         string
	required        bool
	input           textinput.Model
	validationError string
	cancelled       bool
	keyMap          textInputPromptKeyMap
}

type textInputPromptKeyMap struct {
	confirm key.Binding
	cancel  key.Binding
}

func (model *textInputPromptModel) Init() tea.Cmd {
	return textinput.Blink
}

func (model *textInputPromptModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	keyMessage, ok := msg.(tea.KeyMsg)
	if ok {
		switch {
		case key.Matches(keyMessage, model.keyMap.cancel):
			model.cancelled = true
			return model, tea.Quit
		case key.Matches(keyMessage, model.keyMap.confirm):
			value := strings.TrimSpace(model.input.Value())
			if model.required && value == "" {
				model.validationError = textInputPromptRequiredMessage
				return model, nil
			}

			model.validationError = ""
			return model, tea.Quit
		}
	}

	var command tea.Cmd
	model.input, command = model.input.Update(msg)

	if model.validationError != "" && strings.TrimSpace(model.input.Value()) != "" {
		model.validationError = ""
	}

	return model, command
}

func (model *textInputPromptModel) View() string {
	titleStyle := lipgloss.NewStyle().Bold(true)
	errorStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("9"))

	baseOutput := fmt.Sprintf("%s\n%s", titleStyle.Render(model.message), model.input.View())
	if model.validationError == "" {
		return strings.TrimSpace(baseOutput)
	}

	return strings.TrimSpace(fmt.Sprintf("%s\n%s", baseOutput, errorStyle.Render(model.validationError)))
}

func resolveTextInputPrompt(promptInput TextInputPrompt) (TextInputPrompt, error) {
	promptInput.Message = strings.TrimSpace(promptInput.Message)
	if promptInput.Message == "" {
		return TextInputPrompt{}, ErrTextInputPromptMessageRequired
	}

	promptInput.DefaultValue = strings.TrimSpace(promptInput.DefaultValue)

	return promptInput, nil
}
