package main

import (
	"errors"

	"github.com/spf13/cobra"
)

type versionCommandHandler func(cmd *cobra.Command) error

func newVersionCommand(handle versionCommandHandler) (*cobra.Command, error) {
	if handle == nil {
		return nil, errors.New("version handler is required")
	}

	return &cobra.Command{
		Use:           "version",
		Short:         "Print version information",
		SilenceErrors: true,
		SilenceUsage:  true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return handle(cmd)
		},
	}, nil
}
