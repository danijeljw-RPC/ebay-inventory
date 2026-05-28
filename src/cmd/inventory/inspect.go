package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/repasscloud/inventory/internal/schema"
	"github.com/spf13/cobra"
)

var inspectFlags struct {
	asJSON bool
}

func newInspectCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "inspect [json-file]",
		Short: "Pretty-print a summary of a captured JSON file",
		Long: `Inspect reads a JSON file and prints a human-readable summary of the key fields.
Shows: machine identity, hardware summary, WWAN status, condition grade.`,
		Args: cobra.MaximumNArgs(1),
		RunE: runInspect,
	}

	cmd.Flags().BoolVar(&inspectFlags.asJSON, "json", false, "Output as JSON instead of human-readable")

	return cmd
}

func runInspect(cmd *cobra.Command, args []string) error {
	var data []byte
	var err error

	if len(args) == 0 {
		// Read from stdin
		data, err = readStdin()
		if err != nil {
			return fmt.Errorf("read stdin: %w", err)
		}
	} else {
		data, err = os.ReadFile(args[0])
		if err != nil {
			return fmt.Errorf("read file %q: %w", args[0], err)
		}
	}

	var root schema.ListingRoot
	if err := json.Unmarshal(data, &root); err != nil {
		return fmt.Errorf("parse JSON: %w", err)
	}

	if inspectFlags.asJSON {
		return printInspectJSON(cmd, &root)
	}
	return printInspectHuman(cmd, &root)
}

// printInspectHuman prints a formatted human-readable summary.
func printInspectHuman(cmd *cobra.Command, root *schema.ListingRoot) error {
	out := cmd.OutOrStdout()

	fmt.Fprintln(out, "=== Machine Summary ===")
	fmt.Fprintf(out, "  Manufacturer  : %s\n", root.Machine.Manufacturer)
	fmt.Fprintf(out, "  Model         : %s\n", root.Machine.Model)
	fmt.Fprintf(out, "  SKU           : %s\n", root.Machine.SystemSKUNumber)
	fmt.Fprintf(out, "  Machine Type  : %s\n", root.Machine.MachineType)
	fmt.Fprintf(out, "  Serial        : %s\n", root.Machine.Serial)
	fmt.Fprintf(out, "  Hostname      : %s\n", root.Machine.Hostname)
	fmt.Fprintln(out, "")

	fmt.Fprintln(out, "=== Hardware ===")
	fmt.Fprintf(out, "  CPU           : %s (%d cores / %d threads)\n",
		root.Hardware.CPU.Name, root.Hardware.CPU.Cores, root.Hardware.CPU.Threads)
	fmt.Fprintf(out, "  RAM           : %dGB\n", root.Hardware.RAM.ReadableGB)

	if len(root.Hardware.Storage.Disks) > 0 {
		disk := root.Hardware.Storage.Disks[0]
		fmt.Fprintf(out, "  Storage       : %dGB %s\n", disk.SizeGB, disk.BusType)
	}
	fmt.Fprintln(out, "")

	fmt.Fprintln(out, "=== OS ===")
	fmt.Fprintf(out, "  OS            : %s\n", root.OS.Product)
	if root.OS.DisplayVersion != "" {
		fmt.Fprintf(out, "  Version       : %s\n", root.OS.DisplayVersion)
	}
	fmt.Fprintln(out, "")

	fmt.Fprintln(out, "=== WWAN ===")
	fmt.Fprintf(out, "  Confidence    : %s\n", root.WWAN.Confidence)
	fmt.Fprintf(out, "  Modem found   : %v\n", root.WWAN.ModemDetected)
	if root.WWAN.CapableChassisKnown != nil {
		fmt.Fprintf(out, "  Chassis cap.  : %v\n", *root.WWAN.CapableChassisKnown)
	}
	if len(root.WWAN.Devices) > 0 {
		fmt.Fprintf(out, "  Devices       : %d found\n", len(root.WWAN.Devices))
		for _, d := range root.WWAN.Devices {
			fmt.Fprintf(out, "    - %s (%s)\n", d.Name, d.ConfidenceLevel)
		}
	}
	if root.WWAN.Notes != "" {
		fmt.Fprintf(out, "  Notes         : %s\n", root.WWAN.Notes)
	}
	fmt.Fprintln(out, "")

	fmt.Fprintln(out, "=== Condition ===")
	fmt.Fprintf(out, "  Grade         : %s\n", root.Condition.Grade)
	if root.Condition.Note != "" {
		fmt.Fprintf(out, "  Note          : %s\n", root.Condition.Note)
	}

	return nil
}

// printInspectJSON prints the root as pretty-printed JSON.
func printInspectJSON(cmd *cobra.Command, root *schema.ListingRoot) error {
	data, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal JSON: %w", err)
	}
	fmt.Fprintln(cmd.OutOrStdout(), string(data))
	return nil
}

// readStdin reads all bytes from os.Stdin.
func readStdin() ([]byte, error) {
	return io.ReadAll(os.Stdin)
}
