package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/repasscloud/inventory/internal/schema"
	"github.com/spf13/cobra"
)

func newValidateCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "validate [json-file]",
		Short: "Validate a JSON file against the inventory schema",
		Long: `Validate reads a JSON file and checks it against the inventory schema.
Prints field-level errors if any. Exits non-zero if the file is invalid.`,
		Args: cobra.ExactArgs(1),
		RunE: runValidate,
	}
}

func runValidate(cmd *cobra.Command, args []string) error {
	path := args[0]

	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read file %q: %w", path, err)
	}

	var root schema.ListingRoot
	if err := json.Unmarshal(data, &root); err != nil {
		return fmt.Errorf("parse JSON: %w", err)
	}

	errs := schema.Validate(&root)
	if len(errs) == 0 {
		fmt.Fprintf(cmd.OutOrStdout(), "OK: %s is valid\n", path)
		return nil
	}

	fmt.Fprintf(cmd.OutOrStderr(), "INVALID: %s has %d error(s):\n", path, len(errs))
	for _, e := range errs {
		fmt.Fprintf(cmd.OutOrStderr(), "  - %s\n", e.Error())
	}
	return fmt.Errorf("validation failed with %d error(s)", len(errs))
}
