package prompt

import (
	"errors"
	"io"

	"github.com/mattn/go-isatty"
)

var ErrInteractivePromptRequired = errors.New("interactive prompt requires terminal stdin and stderr")

var (
	ErrPromptInputRequired  = errors.New("prompt input is required")
	ErrPromptOutputRequired = errors.New("prompt output is required")
)

type Deps struct {
	Input  io.Reader
	Output io.Writer
}

type Prompter struct {
	input  io.Reader
	output io.Writer
}

func New(deps Deps) (*Prompter, error) {
	if deps.Input == nil {
		return nil, ErrPromptInputRequired
	}

	if deps.Output == nil {
		return nil, ErrPromptOutputRequired
	}

	return &Prompter{input: deps.Input, output: deps.Output}, nil
}

type fileDescriptorProvider interface {
	Fd() uintptr
}

func hasInteractivePromptIO(input io.Reader, output io.Writer) bool {
	inputDescriptor, inputDescriptorAvailable := input.(fileDescriptorProvider)
	if !inputDescriptorAvailable {
		return false
	}

	outputDescriptor, outputDescriptorAvailable := output.(fileDescriptorProvider)
	if !outputDescriptorAvailable {
		return false
	}

	if !isatty.IsTerminal(inputDescriptor.Fd()) {
		return false
	}

	if !isatty.IsTerminal(outputDescriptor.Fd()) {
		return false
	}

	return true
}
