package main

import (
	"fmt"
	"regexp"
	"strings"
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
