package main

import (
	"fmt"
	"os"

	"github.com/repasscloud/inventory/internal/logging"
	"github.com/repasscloud/inventory/internal/schema"
	"github.com/spf13/cobra"
	"go.uber.org/zap"
)

// globalLogger is the zap logger instance used by all commands.
var globalLogger *zap.Logger

// rootFlags are persistent flags available to all subcommands.
var rootFlags struct {
	verbose   bool
	outputDir string
}

// newRootCmd builds and returns the root cobra command.
func newRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:   "inventory",
		Short: "Unified hardware capture and eBay listing generator",
		Long: `inventory captures machine hardware data on Windows and generates
eBay-ready HTML listings from the captured JSON.

This tool replaces PcDumpTool, PcInventoryTool, and eBayListingGenerator.`,
		Version: schema.ToolVersion,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			var err error
			globalLogger, err = logging.New(rootFlags.verbose)
			if err != nil {
				return fmt.Errorf("init logger: %w", err)
			}
			return nil
		},
		PersistentPostRun: func(cmd *cobra.Command, args []string) {
			if globalLogger != nil {
				_ = globalLogger.Sync()
			}
		},
	}

	// Persistent flags available to all subcommands
	root.PersistentFlags().BoolVarP(&rootFlags.verbose, "verbose", "v", false, "Enable verbose/debug output")
	root.PersistentFlags().StringVar(&rootFlags.outputDir, "output-dir", ".", "Directory for output files")

	// Register subcommands
	root.AddCommand(newCaptureCmd())
	root.AddCommand(newGenerateCmd())
	root.AddCommand(newValidateCmd())
	root.AddCommand(newEnrichCmd())
	root.AddCommand(newInspectCmd())
	root.AddCommand(newMigrateCmd())

	return root
}

// mustLogger returns the global logger, or a no-op logger if not initialized.
func mustLogger() *zap.Logger {
	if globalLogger != nil {
		return globalLogger
	}
	return logging.NewNop()
}

// fatalf prints an error message and exits with code 1.
// Used only at the cmd layer — never in library code.
func fatalf(format string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, "ERROR: "+format+"\n", args...)
	os.Exit(1)
}
