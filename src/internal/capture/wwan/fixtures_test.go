package wwan_test

import (
	"os"
	"path/filepath"
	"testing"
)

// testdataDir is the path to the testdata/fixtures/wmi directory,
// relative to the wwan package directory.
const testdataDir = "../../../testdata/fixtures/wmi"

// loadFixture reads a WMI fixture file and returns its contents as a string.
// Skips the test if the fixture file doesn't exist.
func loadFixture(t *testing.T, filename string) string {
	t.Helper()
	path := filepath.Join(testdataDir, filename)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Skipf("fixture file not available: %s (%v)", path, err)
	}
	return string(data)
}

// loadFixtureOrFail reads a fixture file and fails the test if it doesn't exist.
func loadFixtureOrFail(t *testing.T, filename string) string {
	t.Helper()
	path := filepath.Join(testdataDir, filename)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("required fixture not found: %s (%v)", path, err)
	}
	return string(data)
}
