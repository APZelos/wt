package main

import (
	"errors"

	"github.com/spf13/cobra"
)

type configCommandHandler func(cmd *cobra.Command) error

var ErrConfigHandlerRequired = errors.New("config handler is required")

func newConfigCommand(handle configCommandHandler) (*cobra.Command, error) {
	if handle == nil {
		return nil, ErrConfigHandlerRequired
	}

	return &cobra.Command{
		Use:           "config",
		Short:         "Print effective configuration",
		Args:          cobra.NoArgs,
		SilenceErrors: true,
		SilenceUsage:  true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return handle(cmd)
		},
	}, nil
}
