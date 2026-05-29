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
		Args:  cobra.MinimumNArgs(1),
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
		Args:  cobra.ExactArgs(1),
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
		Args:  cobra.MinimumNArgs(1),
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
