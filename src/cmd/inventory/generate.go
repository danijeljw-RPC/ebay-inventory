package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/repasscloud/inventory/internal/enrichment"
	"github.com/repasscloud/inventory/internal/html"
	"github.com/repasscloud/inventory/internal/schema"
	"github.com/spf13/cobra"
	"go.uber.org/zap"
)

var generateFlags struct {
	out          string
	enrich       bool
	verbose      bool
	validateOnly bool
	noHTML       bool
	template     string
}

func newGenerateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "generate [json-file]",
		Short: "Generate an eBay HTML listing from a JSON file",
		Long: `Generate reads a captured JSON file and produces an eBay-compatible HTML listing.
Reads from stdin if no file is specified. Writes {basename}.html alongside the JSON by default.`,
		Args: cobra.MaximumNArgs(1),
		RunE: runGenerate,
	}

	cmd.Flags().StringVar(&generateFlags.out, "out", "", "Override output HTML file path")
	cmd.Flags().StringVar(&generateFlags.template, "template", "", "Use custom HTML template file")
	cmd.Flags().BoolVar(&generateFlags.enrich, "enrich", false, "Run metadata enrichment before generating HTML")
	cmd.Flags().BoolVar(&generateFlags.verbose, "verbose", false, "Extra debug logging")
	cmd.Flags().BoolVar(&generateFlags.validateOnly, "validate-only", false, "Validate JSON and print result, then exit (no HTML written)")
	cmd.Flags().BoolVar(&generateFlags.noHTML, "no-html", false, "Validate and enrich without writing HTML (debug)")

	return cmd
}

func runGenerate(cmd *cobra.Command, args []string) error {
	log := mustLogger()

	// ---- Step 1: Read input ----
	var rawJSON []byte
	var inputPath string // empty means stdin

	if len(args) == 1 {
		inputPath = args[0]
		fmt.Printf("Reading: %s\n", filepath.Base(inputPath))
		data, err := os.ReadFile(inputPath)
		if err != nil {
			return fmt.Errorf("read file %q: %w", inputPath, err)
		}
		rawJSON = data
		log.Debug("loaded JSON from file", zap.String("path", inputPath))
	} else {
		log.Debug("reading JSON from stdin")
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			return fmt.Errorf("read stdin: %w", err)
		}
		rawJSON = data
	}

	// ---- Step 2: Parse JSON ----
	var root schema.ListingRoot
	if err := json.Unmarshal(rawJSON, &root); err != nil {
		return fmt.Errorf("invalid JSON: %w", err)
	}

	// ---- Step 3: Schema version check ----
	if root.SchemaVersion == 0 {
		fmt.Fprintln(os.Stderr, "WARNING: schema version missing, assuming version 1")
		log.Warn("schema version missing, assuming version 1")
	} else if root.SchemaVersion > schema.CurrentSchemaVersion {
		return fmt.Errorf(
			"JSON was produced by a newer version of inventory (schema v%d); upgrade to read it",
			root.SchemaVersion,
		)
	} else if root.SchemaVersion < schema.CurrentSchemaVersion {
		fmt.Fprintf(os.Stderr, "WARNING: JSON uses older schema v%d; some fields may be missing\n", root.SchemaVersion)
		log.Warn("older schema version", zap.Int("schemaVersion", root.SchemaVersion))
	}

	// ---- Step 4: Validate schema ----
	validationErrs := schema.Validate(&root)
	for _, ve := range validationErrs {
		fmt.Fprintf(os.Stderr, "WARN: [%s] %s\n", ve.Field, ve.Message)
		log.Warn("validation warning", zap.String("field", ve.Field), zap.String("message", ve.Message))
	}

	// ---- Step 5: --validate-only mode ----
	if generateFlags.validateOnly {
		if len(validationErrs) == 0 {
			fmt.Printf("✓ Valid (schema v%d)\n", root.SchemaVersion)
		} else {
			fmt.Printf("✓ Valid (schema v%d, %d validation warning(s))\n", root.SchemaVersion, len(validationErrs))
		}
		// Print machine identity summary
		if root.Machine.Model != "" {
			serial := root.Machine.Serial
			if serial == "" {
				serial = "(no serial)"
			}
			fmt.Printf("  Machine: %s (%s)\n", root.Machine.Model, root.Machine.SystemSKUNumber)
			fmt.Printf("  Serial:  %s\n", serial)
		}
		if len(validationErrs) > 0 {
			fmt.Printf("  %d validation warning(s)\n", len(validationErrs))
			for _, ve := range validationErrs {
				fmt.Printf("  WARN: [%s] %s\n", ve.Field, ve.Message)
			}
		}
		return nil
	}

	// ---- Step 6: Optional enrichment ----
	if generateFlags.enrich {
		fmt.Println("Enriching with catalog metadata...")
		enrichResult, enrichErr := enrichment.Enrich(&root, enrichment.EnrichOptions{
			CachePath: defaultCachePath(),
			Offline:   false,
		})
		if enrichErr != nil {
			log.Warn("enrichment failed", zap.Error(enrichErr))
			fmt.Fprintf(os.Stderr, "WARNING: enrichment failed: %v\n", enrichErr)
		} else {
			if !enrichResult.ModelFound {
				printPSREFWarning(&root)
			}
			for _, w := range enrichResult.Warnings {
				if w.Code == enrichment.WarnSKUNotFound {
					continue // already handled via printPSREFWarning
				}
				fmt.Fprintf(os.Stderr, "WARNING [enrichment/%s]: %s\n", w.Code, w.Message)
				log.Warn("enrichment warning", zap.String("code", w.Code), zap.String("message", w.Message))
			}
		}
	}

	// ---- Step 7: Generate HTML ----
	fmt.Println("Generating HTML...")
	htmlContent, err := html.Generate(&root, html.GenerateOptions{
		TemplatePath: generateFlags.template,
	})
	if err != nil {
		return fmt.Errorf("HTML generation failed: %w", err)
	}
	log.Debug("HTML generated", zap.Int("bytes", len(htmlContent)))

	// ---- Step 8: --no-html mode ----
	if generateFlags.noHTML {
		fmt.Printf("HTML generation successful (%d bytes)\n", len(htmlContent))
		return nil
	}

	// ---- Step 9: Determine output path ----
	if generateFlags.out != "" {
		// Explicit --out flag
		outputPath := generateFlags.out
		if err := os.WriteFile(outputPath, []byte(htmlContent), 0644); err != nil {
			return fmt.Errorf("write HTML file %q: %w", outputPath, err)
		}
		fmt.Printf("Generated: %s (%d bytes)\n", filepath.Base(outputPath), len(htmlContent))
		log.Info("HTML written", zap.String("output", outputPath))
		return nil
	}

	if inputPath != "" {
		// Derive output path from input path
		outputPath := deriveHTMLOutputPath(inputPath)
		if err := os.WriteFile(outputPath, []byte(htmlContent), 0644); err != nil {
			return fmt.Errorf("write HTML file %q: %w", outputPath, err)
		}
		fmt.Printf("Generated: %s (%d bytes)\n", filepath.Base(outputPath), len(htmlContent))
		log.Info("HTML written", zap.String("output", outputPath))
		return nil
	}

	// stdin input — write HTML to stdout
	_, err = os.Stdout.WriteString(htmlContent)
	return err
}

// deriveHTMLOutputPath replaces the .json extension with .html.
// If the path has no extension, .html is appended.
// "capture.json"       → "capture.html"
// "machine"            → "machine.html"
// "path/to/file.json"  → "path/to/file.html"
func deriveHTMLOutputPath(inputPath string) string {
	ext := filepath.Ext(inputPath)
	if strings.EqualFold(ext, ".json") {
		return inputPath[:len(inputPath)-len(ext)] + ".html"
	}
	if ext == "" {
		return inputPath + ".html"
	}
	// Some other extension — append .html
	return inputPath + ".html"
}

// defaultCachePath returns the platform-appropriate metadata cache path.
// Windows: %USERPROFILE%\.inventory\catalog.json
// macOS:   ~/.inventory/catalog.json
func defaultCachePath() string {
	if home, err := os.UserHomeDir(); err == nil {
		return filepath.Join(home, ".inventory", "catalog.json")
	}
	return "catalog.json"
}
