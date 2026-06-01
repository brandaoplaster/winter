package main

import (
	"github.com/spf13/cobra"
)

func generateCommand() *cobra.Command {
	gen := &cobra.Command{
		Use:     "generate",
		Aliases: []string{"g"},
		Short:   "Generate code (model, controller, crud)",
	}
	gen.AddCommand(
		modelCmd(),
		controllerCmd(),
		crudCmd(),
	)
	return gen
}

func modelCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "model [Name] [field:type...]",
		Short: "Generate a model",
		Args:  requireMinArgs(1, "winter generate model <Name> [field:type...]", "winter generate model User name:string"),
		RunE: func(_ *cobra.Command, args []string) error {
			if err := validateName(args[0]); err != nil {
				return err
			}
			if err := validationFields(args[1:]); err != nil {
				return err
			}
			return nil
		},
	}
}

func controllerCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "controller [Name]",
		Short: "Generate a controller (handler)",
		Args:  requireExactArgs(1, "winter generate controller <Name>", "winter generate controller User"),
		RunE: func(_ *cobra.Command, args []string) error {
			if err := validateName(args[0]); err != nil {
				return err
			}
			return nil
		},
	}
}

func crudCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "crud [Name] [field:type...]",
		Short: "Generate model, handler, migration and routes",
		Args:  requireMinArgs(1, "winter generate crud <Name> [field:type...]", "winter generate crud User name:string"),
		RunE: func(_ *cobra.Command, args []string) error {
			if err := validateName(args[0]); err != nil {
				return err
			}
			if err := validationFields(args[1:]); err != nil {
				return err
			}
			return nil
		},
	}
}
