package main

import (
	"github.com/spf13/cobra"
)

var migrateFlags struct {
	dir             string
	out             string
	continueOnError bool
}

func newMigrateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "migrate-legacy",
		Short: "Import legacy JSON captures to the new schema format",
		Long: `migrate-legacy imports legacy eBayListingGenerator JSON files into the new
inventory JSON schema format.

All imported files will have:
  - wwan.wwanConfidence = "unknown"
  - tool.capturedBy = "migrate-legacy"

Run 'inventory enrich' on the output files to attempt WWAN detection.`,
		RunE: runMigrate,
	}

	cmd.Flags().StringVar(&migrateFlags.dir, "dir", "", "Directory containing legacy JSON files (required)")
	cmd.Flags().StringVar(&migrateFlags.out, "out", "", "Output directory for converted JSON files")
	cmd.Flags().BoolVar(&migrateFlags.continueOnError, "continue-on-error", false, "Do not abort on first parse failure")

	return cmd
}

func runMigrate(cmd *cobra.Command, args []string) error {
	// TODO: implement
	// 1. Scan migrateFlags.dir for *.json files
	// 2. For each file: migration.ImportLegacyJSON(path)
	// 3. schema.Validate(root)
	// 4. Write to out directory
	// 5. Report success/failure per file
	cmd.Println("migrate-legacy: TODO: not yet implemented")
	return nil
}
