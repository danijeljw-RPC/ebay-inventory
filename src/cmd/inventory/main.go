// Command inventory is the unified hardware capture and eBay listing generation tool.
// It replaces all three legacy tools: PcDumpTool, PcInventoryTool, and eBayListingGenerator.
//
// Usage:
//
//	inventory capture        Capture hardware data on this machine (requires Windows + Admin)
//	inventory generate       Generate an eBay HTML listing from a JSON file
//	inventory validate       Validate a JSON file against the schema
//	inventory enrich         Fetch metadata from GitHub catalog and merge into JSON
//	inventory inspect        Show current machine identity and metadata match
//	inventory migrate-legacy Import legacy TXT/JSON captures to new JSON format
package main

import "os"

func main() {
	if err := newRootCmd().Execute(); err != nil {
		os.Exit(1)
	}
}
