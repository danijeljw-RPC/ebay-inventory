package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/repasscloud/inventory/internal/enrichment"
	"github.com/repasscloud/inventory/internal/schema"
	"github.com/spf13/cobra"
	"go.uber.org/zap"
)

var enrichFlags struct {
	out     string
	catalog string
}

func newEnrichCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:          "enrich [json-file]",
		Short:        "Fetch metadata from GitHub catalog and merge into JSON",
		Long: `Enrich reads a captured JSON file, looks up the machine model in the GitHub-hosted
catalog, and merges metadata (dimensions, weight, screen brightness, WWAN capability).
Prints a PSREF warning if the model is not found in the catalog.`,
		Args:         cobra.ExactArgs(1),
		RunE:         runEnrich,
		SilenceErrors: true,
		SilenceUsage:  true,
	}

	cmd.Flags().StringVar(&enrichFlags.out, "out", "", "Write enriched JSON to a different file (default: overwrite input file)")
	cmd.Flags().StringVar(&enrichFlags.catalog, "catalog", "", "Use a local catalog file instead of fetching from GitHub")

	return cmd
}

func runEnrich(cmd *cobra.Command, args []string) error {
	log := mustLogger()
	inputPath := args[0]

	// 1. Read the JSON file.
	data, err := os.ReadFile(inputPath)
	if err != nil {
		return fmt.Errorf("read %q: %w", inputPath, err)
	}

	var root schema.ListingRoot
	if err := json.Unmarshal(data, &root); err != nil {
		return fmt.Errorf("parse %q: %w", inputPath, err)
	}

	// 2. Build enrichment options.
	opts := enrichment.EnrichOptions{}

	if enrichFlags.catalog != "" {
		// Load local catalog file and use it as an offline cache.
		catalogData, err := os.ReadFile(enrichFlags.catalog)
		if err != nil {
			return fmt.Errorf("read catalog %q: %w", enrichFlags.catalog, err)
		}
		tmpPath := filepath.Join(os.TempDir(), "inventory_enrich_catalog.json")
		if err := os.WriteFile(tmpPath, catalogData, 0644); err != nil {
			return fmt.Errorf("write temp catalog: %w", err)
		}
		opts.CachePath = tmpPath
		opts.Offline = true
	}

	// 3. Run enrichment.
	fmt.Printf("Enriching %s...\n", inputPath)
	result, enrichErr := enrichment.Enrich(&root, opts)
	if enrichErr != nil {
		log.Warn("enrichment error", zap.Error(enrichErr))
		return fmt.Errorf("enrichment failed: %w", enrichErr)
	}

	// 4. Print any enrichment warnings (excluding SKU_NOT_FOUND, handled below).
	for _, w := range result.Warnings {
		if w.Code == enrichment.WarnSKUNotFound {
			continue
		}
		fmt.Fprintf(os.Stderr, "WARNING [enrichment/%s]: %s\n", w.Code, w.Message)
		log.Warn("enrichment warning", zap.String("code", w.Code), zap.String("message", w.Message))
	}

	// 5. Handle not-found: print a clear warning and exit non-zero without touching the file.
	if !result.ModelFound {
		sku := root.Machine.SystemSKUNumber
		if sku == "" {
			sku = root.Machine.MachineType
		}
		catalogSource := enrichment.DefaultCatalogURL
		if enrichFlags.catalog != "" {
			catalogSource = enrichFlags.catalog
		}
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintf(os.Stderr, "WARNING: No catalog metadata found for SKU %q.\n", sku)
		fmt.Fprintf(os.Stderr, "Catalog source: %s\n", catalogSource)
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "Add an entry to the catalog and re-run:")
		fmt.Fprintf(os.Stderr, "  inventory enrich %s\n", inputPath)
		// File is intentionally not written — return a typed error for non-zero exit.
		return fmt.Errorf("no catalog metadata found for SKU %q — file not modified", sku)
	}

	// 6. Marshal enriched JSON.
	enrichedData, err := json.MarshalIndent(&root, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal enriched JSON: %w", err)
	}

	// 7. Determine output path.
	outputPath := inputPath
	if enrichFlags.out != "" {
		outputPath = enrichFlags.out
	}

	// 8. Write output — only on success to avoid truncating the file on error.
	if err := os.WriteFile(outputPath, enrichedData, 0644); err != nil {
		return fmt.Errorf("write %q: %w", outputPath, err)
	}

	sku := root.Machine.SystemSKUNumber
	if sku == "" {
		sku = root.Machine.MachineType
	}
	fmt.Printf("Enriched %s using catalog metadata for %s.\n", outputPath, sku)
	log.Info("enrich complete", zap.String("output", outputPath), zap.String("sku", sku))

	return nil
}
