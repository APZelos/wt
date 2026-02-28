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

const (
	defaultSelectOneTitle        = "Choose an option:"
	defaultSelectOneHelpHint     = "? for help"
	defaultSelectOneExpandedHelp = "up/down j/k ctrl+n/ctrl+p move | enter select | esc cancel | ? hide help"

	defaultSelectedColor   = "12"
	defaultUnselectedColor = "8"
	defaultHelpColor       = "8"
)

type SelectOneOption struct {
	Value string
	Label string
}

type SelectOnePrompt struct {
	Title        string
	HelpHint     string
	ExpandedHelp string
	Options      []SelectOneOption
}

var (
	ErrUnexpectedSelectOnePromptResult  = errors.New("unexpected select-one prompt result")
	ErrSelectOnePromptSelectionRequired = errors.New("select-one prompt selection is required")
	ErrSelectOnePromptOptionsRequired   = errors.New("select-one prompt options are required")
	ErrSelectOnePromptOption            = errors.New("select-one prompt option")
)

func (prompter *Prompter) SelectOne(ctx context.Context, promptInput SelectOnePrompt) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", fmt.Errorf("select-one prompt canceled before start: %w", err)
	}

	if !hasInteractivePromptIO(prompter.input, prompter.output) {
		return "", ErrInteractivePromptRequired
	}

	resolvedPrompt, err := resolveSelectOnePrompt(promptInput)
	if err != nil {
		return "", err
	}

	options := make([]selectOneOption, 0, len(resolvedPrompt.Options))
	for _, option := range resolvedPrompt.Options {
		options = append(options, selectOneOption{value: option.Value, label: option.Label})
	}

	promptModel := &selectOnePromptModel{
		title:         resolvedPrompt.Title,
		helpHint:      resolvedPrompt.HelpHint,
		expandedHelp:  resolvedPrompt.ExpandedHelp,
		options:       options,
		selectedIndex: -1,
		keyMap: selectOnePromptKeyMap{
			next: key.NewBinding(
				key.WithKeys("down", "j", "ctrl+n"),
			),
			prev: key.NewBinding(
				key.WithKeys("up", "k", "ctrl+p"),
			),
			confirm: key.NewBinding(
				key.WithKeys("enter"),
			),
			cancel: key.NewBinding(
				key.WithKeys("ctrl+c", "esc"),
			),
			help: key.NewBinding(
				key.WithKeys("?"),
			),
		},
	}
	program := tea.NewProgram(promptModel, tea.WithInput(prompter.input), tea.WithOutput(prompter.output))

	result, err := program.Run()
	if err != nil {
		return "", fmt.Errorf("run select-one prompt: %w", err)
	}

	resolvedModel, ok := result.(*selectOnePromptModel)
	if !ok {
		return "", ErrUnexpectedSelectOnePromptResult
	}

	if resolvedModel.cancelled {
		return "", context.Canceled
	}

	if resolvedModel.selectedIndex < 0 || resolvedModel.selectedIndex >= len(resolvedModel.options) {
		return "", ErrSelectOnePromptSelectionRequired
	}

	return resolvedModel.options[resolvedModel.selectedIndex].value, nil
}

type selectOnePromptModel struct {
	title         string
	helpHint      string
	expandedHelp  string
	options       []selectOneOption
	selectedIndex int
	cancelled     bool
	showHelp      bool
	keyMap        selectOnePromptKeyMap
}

type selectOneOption struct {
	value string
	label string
}

type selectOnePromptKeyMap struct {
	next    key.Binding
	prev    key.Binding
	confirm key.Binding
	cancel  key.Binding
	help    key.Binding
}

func (model *selectOnePromptModel) Init() tea.Cmd {
	return nil
}

func (model *selectOnePromptModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	keyMessage, ok := msg.(tea.KeyMsg)
	if !ok {
		return model, nil
	}

	switch {
	case key.Matches(keyMessage, model.keyMap.cancel):
		model.cancelled = true
		return model, tea.Quit
	case key.Matches(keyMessage, model.keyMap.help):
		model.showHelp = !model.showHelp
		return model, nil
	case key.Matches(keyMessage, model.keyMap.next):
		model.selectedIndex = nextOptionIndex(model.selectedIndex, len(model.options))
		return model, nil
	case key.Matches(keyMessage, model.keyMap.prev):
		model.selectedIndex = previousOptionIndex(model.selectedIndex, len(model.options))
		return model, nil
	case key.Matches(keyMessage, model.keyMap.confirm):
		if model.selectedIndex >= 0 {
			return model, tea.Quit
		}
		return model, nil
	default:
		return model, nil
	}
}

func (model *selectOnePromptModel) View() string {
	titleStyle := lipgloss.NewStyle().Bold(true)
	selectedStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(defaultSelectedColor))
	unselectedStyle := lipgloss.NewStyle().Foreground(lipgloss.Color(defaultUnselectedColor))
	controlsStyle := lipgloss.NewStyle().Foreground(lipgloss.Color(defaultHelpColor))

	optionsOutput := make([]string, 0, len(model.options))
	for optionIndex, option := range model.options {
		indicator := " "
		optionStyle := unselectedStyle
		if optionIndex == model.selectedIndex {
			indicator = ">"
			optionStyle = selectedStyle
		}

		optionsOutput = append(optionsOutput, optionStyle.Render(fmt.Sprintf("%s %s", indicator, option.label)))
	}

	controlsHint := model.helpHint
	if model.showHelp {
		controlsHint = model.expandedHelp
	}

	return strings.TrimSpace(fmt.Sprintf(`
%s
%s

%s
`,
		titleStyle.Render(model.title),
		strings.Join(optionsOutput, "\n"),
		controlsStyle.Render(controlsHint),
	))
}

func resolveSelectOnePrompt(promptInput SelectOnePrompt) (SelectOnePrompt, error) {
	promptInput.Title = strings.TrimSpace(promptInput.Title)
	if promptInput.Title == "" {
		promptInput.Title = defaultSelectOneTitle
	}

	promptInput.HelpHint = strings.TrimSpace(promptInput.HelpHint)
	if promptInput.HelpHint == "" {
		promptInput.HelpHint = defaultSelectOneHelpHint
	}

	promptInput.ExpandedHelp = strings.TrimSpace(promptInput.ExpandedHelp)
	if promptInput.ExpandedHelp == "" {
		promptInput.ExpandedHelp = defaultSelectOneExpandedHelp
	}

	if len(promptInput.Options) == 0 {
		return SelectOnePrompt{}, ErrSelectOnePromptOptionsRequired
	}

	resolvedOptions := make([]SelectOneOption, 0, len(promptInput.Options))
	for optionIndex, option := range promptInput.Options {
		resolvedOption, err := resolveSelectOneOption(option, optionIndex)
		if err != nil {
			return SelectOnePrompt{}, err
		}

		resolvedOptions = append(resolvedOptions, resolvedOption)
	}

	promptInput.Options = resolvedOptions

	return promptInput, nil
}

func resolveSelectOneOption(option SelectOneOption, optionIndex int) (SelectOneOption, error) {
	option.Value = strings.TrimSpace(option.Value)
	if option.Value == "" {
		return SelectOneOption{}, fmt.Errorf("%w #%d value is required", ErrSelectOnePromptOption, optionIndex+1)
	}

	option.Label = strings.TrimSpace(option.Label)
	if option.Label == "" {
		option.Label = option.Value
	}

	return option, nil
}

func nextOptionIndex(currentIndex int, optionCount int) int {
	if optionCount == 0 {
		return -1
	}

	if currentIndex < 0 {
		return 0
	}

	return (currentIndex + 1) % optionCount
}

func previousOptionIndex(currentIndex int, optionCount int) int {
	if optionCount == 0 {
		return -1
	}

	if currentIndex < 0 {
		return optionCount - 1
	}

	return (currentIndex - 1 + optionCount) % optionCount
}
