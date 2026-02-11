package shell

import (
	"errors"
	"fmt"
)

type Shell string

const (
	ShellZsh Shell = "zsh"
)

var ErrUnsupportedShell = errors.New("unsupported shell")

func RenderInitScript(shell Shell) (string, error) {
	switch shell {
	case ShellZsh:
		return renderZshInitScript(), nil
	default:
		return "", fmt.Errorf(`%w %q (supported: %s)`, ErrUnsupportedShell, shell, ShellZsh)
	}
}
