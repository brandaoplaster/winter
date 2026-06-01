package main

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/spf13/cobra"
)

func validateName(name string) error {
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("name cannot be empty")
	}
	if !regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_]*$`).MatchString(name) {
		return fmt.Errorf("invalid name %q, use only letters, numbers and _", name)
	}
	return nil
}

func validationFields(fields []string) error {
	for _, f := range fields {
		parts := strings.SplitN(f, ":", 2)
		if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
			return fmt.Errorf("Invalid field %q, use format name:type", f)
		}
	}
	return nil
}

func requireExactArgs(n int, usage, example string) cobra.PositionalArgs {
	return func(_ *cobra.Command, args []string) error {
		switch {
		case len(args) < n:
			return fmt.Errorf("missing required argument(s)\n\nUsage:  %s\nExample: %s", usage, example)
		case len(args) > n:
			return fmt.Errorf("too many arguments\n\nUsage: %s", usage)
		default:
			return nil
		}
	}
}

func requireMinArgs(n int, usage, example string) cobra.PositionalArgs {
	return func(_ *cobra.Command, args []string) error {
		if len(args) < n {
			return fmt.Errorf("missing required argument(s)\n\nUsage:  %s\nExample: %s", usage, example)
		}
		return nil
	}
}
