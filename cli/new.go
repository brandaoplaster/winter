package main

import (
	"os"

	"github.com/spf13/cobra"
)

var devPath string

func newCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "new [name]",
		Short: "Create a new project",
		Args:  requireExactArgs(1, "winter new <name>", "winter new myapp"),
		RunE: func(_ *cobra.Command, args []string) error {
			if err := validateName(args[0]); err != nil {
				return err
			}
			path := devPath
			if path == "" {
				path = os.Getenv("WINTER_ROOT")
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&devPath, "dev", "", "local path to winter framework (replace in go.mod)")
	return cmd
}
