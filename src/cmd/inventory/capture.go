package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"runtime"

	"github.com/repasscloud/inventory/internal/capture"
	"github.com/repasscloud/inventory/internal/condition"
	"github.com/repasscloud/inventory/internal/enrichment"
	"github.com/repasscloud/inventory/internal/html"
	"github.com/repasscloud/inventory/internal/platform"
	"github.com/repasscloud/inventory/internal/schema"
	"github.com/spf13/cobra"
	"go.uber.org/zap"
)

// captureFlags holds flags for the capture command.
var captureFlags struct {
	out           string
	skipCondition bool
	noEnrich      bool
	offline       bool
	htmlFlag      bool
	verbose       bool
}

func newCaptureCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "capture",
		Short: "Capture hardware data on this machine",
		Long: `Capture detects all hardware components of the current machine and writes
a JSON file named {serial}.json to the current directory.

Requires Windows and Administrator privileges for full WMI access.
Some queries degrade gracefully without elevation.`,
		RunE: runCapture,
	}

	cmd.Flags().StringVar(&captureFlags.out, "out", "", "Override output file path")
	cmd.Flags().BoolVar(&captureFlags.skipCondition, "skip-condition", false, "Skip interactive condition prompts")
	cmd.Flags().BoolVar(&captureFlags.noEnrich, "no-enrich", false, "Do not attempt metadata enrichment after capture")
	cmd.Flags().BoolVar(&captureFlags.offline, "offline", false, "Skip network enrichment (use local cache only)")
	cmd.Flags().BoolVar(&captureFlags.htmlFlag, "html", false, "Also generate HTML listing after capture")
	cmd.Flags().BoolVar(&captureFlags.verbose, "verbose", false, "Extra debug output via logger")

	return cmd
}

func runCapture(cmd *cobra.Command, args []string) error {
	log := mustLogger()

	// 1. Platform check — capture is Windows-only.
	if runtime.GOOS != "windows" {
		return fmt.Errorf("capture requires Windows; use 'inventory generate' on other platforms")
	}

	// 2. Admin check — warn but continue (some WMI queries need elevation, not all).
	if !isAdmin() {
		fmt.Fprintln(os.Stderr, "WARNING: Not running as Administrator. Some hardware queries (battery WMI, WWAN) may be incomplete.")
		log.Warn("running without Administrator privileges — some WMI queries may fail")
	}

	// 3. Determine operator name.
	operatorName := ""
	if u, err := user.Current(); err == nil {
		operatorName = u.Username
	}

	// 4. Create the platform runner (Windows).
	runner := platform.NewPlatformRunner()

	opts := capture.Options{
		SkipCondition: captureFlags.skipCondition,
		NoEnrich:      captureFlags.noEnrich,
		Offline:       captureFlags.offline,
		GenerateHTML:  captureFlags.htmlFlag,
		OutputPath:    captureFlags.out,
		OperatorName:  operatorName,
	}

	// 5. Show detecting hardware progress line.
	fmt.Println("Detecting hardware...")

	// 6. Run capture.
	captureResult, err := capture.Run(runner, opts)
	if err != nil {
		return fmt.Errorf("hardware capture failed: %w", err)
	}

	root := captureResult.Root

	// 7. Print hardware summary to stdout.
	printHardwareSummary(root, captureResult.Errors)

	// 8. Print non-fatal capture warnings.
	if len(captureResult.Errors) > 0 && captureFlags.verbose {
		fmt.Printf("\nCapture warnings (%d):\n", len(captureResult.Errors))
		for _, e := range captureResult.Errors {
			fmt.Printf("  %s\n", e.Error())
		}
	}

	// 9. Condition prompt.
	if !captureFlags.skipCondition {
		prompter := condition.NewPrompter(os.Stdin, os.Stdout, operatorName)
		cond, err := prompter.Prompt()
		if err != nil {
			return fmt.Errorf("condition prompt failed: %w", err)
		}
		root.Condition = *cond
	}

	// 10. Enrichment.
	if !captureFlags.noEnrich {
		fmt.Println("\nEnriching with catalog metadata...")
		enrichResult, enrichErr := enrichment.Enrich(root, enrichment.EnrichOptions{
			Offline: captureFlags.offline,
		})
		if enrichErr != nil {
			log.Warn("enrichment failed", zap.Error(enrichErr))
			fmt.Fprintf(os.Stderr, "WARNING: enrichment failed: %v\n", enrichErr)
		} else {
			if !enrichResult.ModelFound {
				printPSREFWarning(root)
			}
			for _, w := range enrichResult.Warnings {
				if w.Code == enrichment.WarnSKUNotFound {
					// Already printed via printPSREFWarning
					continue
				}
				fmt.Fprintf(os.Stderr, "WARNING [enrichment/%s]: %s\n", w.Code, w.Message)
				log.Warn("enrichment warning", zap.String("code", w.Code), zap.String("message", w.Message))
			}
		}
	}

	// 11. Validate schema — print warnings but don't abort.
	if validationErrs := schema.Validate(root); len(validationErrs) > 0 {
		fmt.Fprintf(os.Stderr, "\nSchema validation warnings (%d):\n", len(validationErrs))
		for _, ve := range validationErrs {
			fmt.Fprintf(os.Stderr, "  [%s] %s\n", ve.Field, ve.Message)
		}
	}

	// 12. Determine output path.
	outputPath := captureFlags.out
	if outputPath == "" {
		serial := root.Machine.Serial
		if serial == "" {
			serial = "unknown"
		}
		outputPath = serial + ".json"
	}
	// Apply output directory if set.
	if rootFlags.outputDir != "." && rootFlags.outputDir != "" {
		if !filepath.IsAbs(outputPath) {
			outputPath = filepath.Join(rootFlags.outputDir, outputPath)
		}
	}

	// 13. Write JSON to file.
	jsonData, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal JSON: %w", err)
	}
	if err := os.WriteFile(outputPath, jsonData, 0644); err != nil {
		return fmt.Errorf("write JSON file %q: %w", outputPath, err)
	}

	fmt.Printf("\nCapture complete. Output: %s\n", outputPath)
	log.Info("capture complete", zap.String("output", outputPath))

	// 14. If --html flag set, run html.Generate() and write {serial}.html.
	if captureFlags.htmlFlag {
		htmlPath := replaceExt(outputPath, ".html")
		htmlOutput, err := html.Generate(root, html.GenerateOptions{})
		if err != nil {
			return fmt.Errorf("HTML generation failed: %w", err)
		}
		if err := os.WriteFile(htmlPath, []byte(htmlOutput), 0644); err != nil {
			return fmt.Errorf("write HTML file %q: %w", htmlPath, err)
		}
		fmt.Printf("HTML listing:  %s\n", htmlPath)
		log.Info("HTML generated", zap.String("output", htmlPath))
	}

	return nil
}

// printHardwareSummary prints a human-readable hardware summary to stdout.
func printHardwareSummary(root *schema.ListingRoot, errs []*capture.CaptureError) {
	fmt.Println("\nHardware detected:")

	// Machine
	machineLabel := root.Machine.Model
	if machineLabel == "" {
		machineLabel = root.Machine.Manufacturer
	}
	sku := root.Machine.SystemSKUNumber
	if sku != "" {
		machineLabel = fmt.Sprintf("%s (%s)", machineLabel, sku)
	}
	fmt.Printf("  Machine:  %s\n", machineLabel)
	fmt.Printf("  Serial:   %s\n", root.Machine.Serial)

	// CPU
	if root.Hardware.CPU.Name != "" {
		cpuLabel := root.Hardware.CPU.Name
		if root.Hardware.CPU.Cores > 0 {
			cpuLabel = fmt.Sprintf("%s (%dC/%dT)", cpuLabel, root.Hardware.CPU.Cores, root.Hardware.CPU.Threads)
		}
		fmt.Printf("  CPU:      %s\n", cpuLabel)
	}

	// RAM
	if root.Hardware.RAM.ReadableGB > 0 {
		ramLabel := fmt.Sprintf("%d GB", root.Hardware.RAM.ReadableGB)
		// Add memory type from first module if available
		if len(root.Hardware.RAM.Modules) > 0 && root.Hardware.RAM.Modules[0].MemoryType != "" {
			ramLabel = fmt.Sprintf("%s %s", ramLabel, root.Hardware.RAM.Modules[0].MemoryType)
		}
		fmt.Printf("  RAM:      %s\n", ramLabel)
	}

	// Storage
	if len(root.Hardware.Storage.Disks) > 0 {
		disk := root.Hardware.Storage.Disks[0]
		storageLabel := fmt.Sprintf("%d GB %s", disk.SizeGB, busTypeDisplayLabel(disk.BusType))
		if disk.Model != "" {
			storageLabel = fmt.Sprintf("%s (%s)", storageLabel, disk.Model)
		}
		fmt.Printf("  Storage:  %s\n", storageLabel)
	}

	// GPU(s)
	if len(root.Hardware.GPUs) > 0 {
		g := root.Hardware.GPUs[0]
		gpuLabel := g.Name
		if g.IsIntegrated {
			gpuLabel += " (integrated)"
		} else {
			gpuLabel += " (discrete)"
		}
		fmt.Printf("  GPU:      %s\n", gpuLabel)
	}

	// Display
	if root.Hardware.Display.SizeInches > 0 || root.Hardware.Display.MaxResolution != "" {
		displayLabel := fmt.Sprintf("%.1f\"", root.Hardware.Display.SizeInches)
		if root.Hardware.Display.MaxResolution != "" {
			displayLabel = fmt.Sprintf("%s %s", displayLabel, root.Hardware.Display.MaxResolution)
		}
		fmt.Printf("  Display:  %s\n", displayLabel)
	}

	// Battery
	if root.Hardware.Battery.Present {
		battLabel := "Present"
		if root.Hardware.Battery.HealthPct > 0 {
			battLabel = fmt.Sprintf("%.0f%% health", root.Hardware.Battery.HealthPct)
			if root.Hardware.Battery.CycleCount > 0 {
				battLabel = fmt.Sprintf("%s (%d cycles)", battLabel, root.Hardware.Battery.CycleCount)
			}
		}
		fmt.Printf("  Battery:  %s\n", battLabel)
	}

	// WiFi
	if root.Hardware.WiFi.AdapterName != "" {
		wifiLabel := root.Hardware.WiFi.AdapterName
		if root.Hardware.WiFi.Generation != "" {
			wifiLabel = fmt.Sprintf("%s (%s)", root.Hardware.WiFi.Generation, wifiLabel)
		}
		fmt.Printf("  WiFi:     %s\n", wifiLabel)
	}

	// WWAN
	if root.WWAN.ModemDetected && len(root.WWAN.Devices) > 0 {
		wwanLabel := root.WWAN.Devices[0].Name
		wwanLabel = fmt.Sprintf("%s [%s]", wwanLabel, string(root.WWAN.Confidence))
		fmt.Printf("  WWAN:     %s\n", wwanLabel)
	} else if root.WWAN.Confidence == schema.WWANAbsent {
		// Omit if definitely absent
	} else if root.WWAN.Confidence != schema.WWANUnknown {
		fmt.Printf("  WWAN:     %s\n", string(root.WWAN.Confidence))
	}

	// Non-fatal capture warnings summary
	if len(errs) > 0 {
		fmt.Printf("\nWarnings (%d):\n", len(errs))
		for _, e := range errs {
			fmt.Printf("  %s\n", e.Error())
		}
	}
}

// printPSREFWarning prints the PSREF lookup warning when a model is not in the catalog.
func printPSREFWarning(root *schema.ListingRoot) {
	fmt.Fprintln(os.Stderr, "")
	fmt.Fprintln(os.Stderr, "WARNING:")
	fmt.Fprintf(os.Stderr, "No metadata found for machine type %s.\n\n", root.Machine.SystemSKUNumber)
	fmt.Fprintln(os.Stderr, "Please retrieve specifications from Lenovo PSREF and add a metadata entry.")
	fmt.Fprintln(os.Stderr, "")
	fmt.Fprintln(os.Stderr, "Detected:")
	fmt.Fprintf(os.Stderr, "  Model:        %s\n", root.Machine.Model)
	fmt.Fprintf(os.Stderr, "  Machine type: %s\n", root.Machine.MachineType)
	fmt.Fprintf(os.Stderr, "  Serial:       %s\n", root.Machine.Serial)
	if root.Machine.Family != "" {
		fmt.Fprintf(os.Stderr, "  Family:       %s\n", root.Machine.Family)
	}
	fmt.Fprintln(os.Stderr, "")
	fmt.Fprintln(os.Stderr, "Run 'inventory enrich <file.json>' after adding the catalog entry.")
}

// busTypeDisplayLabel maps a BusType to its display string for the hardware summary.
func busTypeDisplayLabel(bt schema.BusType) string {
	switch bt {
	case schema.BusTypeNVMe:
		return "NVMe SSD"
	case schema.BusTypeSATA:
		return "SATA SSD"
	case schema.BusTypeHDD:
		return "HDD"
	case schema.BusTypeUSB:
		return "USB"
	default:
		return "SSD"
	}
}

// replaceExt replaces the file extension of path with newExt.
func replaceExt(path, newExt string) string {
	ext := filepath.Ext(path)
	if ext == "" {
		return path + newExt
	}
	return path[:len(path)-len(ext)] + newExt
}

// isAdmin returns true if the current process appears to have Administrator privileges.
// On non-Windows this is always true (guard upstream with GOOS check).
func isAdmin() bool {
	// On Windows, attempt to open a privileged registry key.
	// This avoids CGO or syscall imports.
	f, err := os.Open("\\\\.\\PHYSICALDRIVE0")
	if err == nil {
		_ = f.Close()
		return true
	}
	return false
}
