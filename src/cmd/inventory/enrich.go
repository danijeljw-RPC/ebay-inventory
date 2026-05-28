package main

import (
	"github.com/spf13/cobra"
)

var enrichFlags struct {
	out     string
	catalog string
}

func newEnrichCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "enrich [json-file]",
		Short: "Fetch metadata from GitHub catalog and merge into JSON",
		Long: `Enrich reads a captured JSON file, looks up the machine model in the GitHub-hosted
catalog, and merges metadata (dimensions, weight, screen brightness, WWAN capability).
Prints a PSREF warning if the model is not found in the catalog.`,
		Args: cobra.MaximumNArgs(1),
		RunE: runEnrich,
	}

	cmd.Flags().StringVar(&enrichFlags.out, "out", "", "Write enriched JSON to a different file")
	cmd.Flags().StringVar(&enrichFlags.catalog, "catalog", "", "Use a local catalog file instead of GitHub")

	return cmd
}

func runEnrich(cmd *cobra.Command, args []string) error {
	// TODO: implement
	// 1. Read JSON
	// 2. cache.IsCacheFresh? Load cache : FetchCatalog
	// 3. catalog.Resolve(systemSKUNumber)
	// 4. Populate metadata.* and wwan.wwanCapableChassisKnown
	// 5. Write enriched JSON
	cmd.Println("enrich: TODO: not yet implemented")
	return nil
}
