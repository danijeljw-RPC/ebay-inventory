# Testing Strategy

Phase 3 — 2026-05-28.

---

## Overview

The test suite is designed around a single core principle: **no real WMI or PowerShell access required to run tests**. All hardware detection is testable via the `PowerShellRunner` interface and mock responses loaded from JSON fixture files.

This enables:
- Tests that run on Windows and macOS (the two supported platforms)
- Tests that run without Administrator privileges
- Deterministic, reproducible test results
- Regression protection against real-hardware variation

Linux is not a target platform. CI runs on Windows and macOS only.

---

## Fixture Strategy

### What are Fixtures?

Fixtures are JSON files that represent the output of real PowerShell/WMI commands captured from real Windows machines. They are stored in:

```
./src/testdata/fixtures/wmi/
```

Each fixture represents the JSON output of a specific WMI query or PowerShell command, exactly as `ConvertTo-Json` would produce it.

### Naming Convention

```
{wmi_class}_{description}.json
```

Examples:
- `pnpentity_wwan_present.json` — Win32_PnPEntity output with Sierra Wireless EM7455
- `win32_computersystem_t580.json` — Win32_ComputerSystem output for a ThinkPad T580
- `win32_physicalmemory_16gb.json` — Win32_PhysicalMemory output for 2x 8GB modules

For capture-level fixtures (full ListingRoot JSON documents):

```
./src/testdata/captures/
```

Naming:
```
{machine}_{wwan_state}.json
```

Examples:
- `t580_wwan_confirmed.json` — T580 with Sierra Wireless EM7455, WWAN confirmed
- `t580_no_wwan.json` — T580 without WWAN card
- `t480_chassis_capable.json` — T480, WWAN-capable chassis, empty slot
- `legacy_import_example.json` — Old eBayListingGenerator format, for migration testing

### How to Add a New Fixture

1. Run the relevant PowerShell command on a real Windows machine:
   ```powershell
   Get-CimInstance -ClassName Win32_PnPEntity -ErrorAction SilentlyContinue |
     Where-Object { ... } |
     Select-Object Name, Description, DeviceID, ClassGuid |
     ConvertTo-Json -Depth 3
   ```

2. Save the output to `./src/testdata/fixtures/wmi/{name}.json`

3. Create a test that loads it via `MockRunner.AddFixture()`:
   ```go
   runner := powershell.NewMockRunner()
   require.NoError(t, runner.AddFixture("Win32_PnPEntity", "../../testdata/fixtures/wmi/pnpentity_wwan_present.json"))
   ```

4. Write assertions against the expected detection result.

### Single Object vs Array Normalization

PowerShell `ConvertTo-Json` outputs a bare JSON object (not array) when exactly one WMI instance is returned. The `NormalizeWMIRows()` function handles this automatically — both formats work with the same test code.

---

## Hardware Mocking

### `PowerShellRunner` Interface

Every capture module takes a `powershell.PowerShellRunner` parameter:

```go
func Detect(runner powershell.PowerShellRunner) (*schema.WWANInfo, error)
func Detect(runner powershell.PowerShellRunner) (*schema.MachineInfo, error)
```

This is the single testability seam. In production, a `WindowsRunner` is injected. In tests, a `MockRunner` is injected.

### `MockRunner` Usage

```go
runner := powershell.NewMockRunner()

// Response matched by substring of the script
runner.AddResponse("Win32_PnPEntity", sierraWirelessJSON)
runner.AddResponse("Get-NetAdapter", wanAdapterJSON)
runner.AddResponse("Win32_NetworkAdapter", `[]`)

// Load response from fixture file
require.NoError(t, runner.AddFixture("Win32_Processor", "../../testdata/fixtures/wmi/win32_processor_i7.json"))

// Set default response (returned when no pattern matches)
runner.SetDefault(`[]`)

// Verify calls were made
assert.True(t, runner.WasCalled("Win32_PnPEntity"))
assert.Equal(t, 1, runner.CallCount("Win32_DiskDrive"))
```

### Pattern Matching

**`QueryWMI` calls use exact class-name matching.** When `AddResponse("Win32_ComputerSystem", ...)` is registered and `QueryWMI("Win32_ComputerSystem", ...)` is called, it matches by exact class name — not substring. This prevents `"Win32_ComputerSystem"` from inadvertently matching `"Win32_ComputerSystemProduct"`.

**`Run()` calls use substring matching.** For raw script calls (non-WMI), the first registered pattern whose string is a substring of the script wins. Register more specific patterns first:

```go
// For Run() calls — more specific first
runner.AddResponse("Win32_Processor", `[{"Name":"Second"}]`) // checked first
runner.AddResponse("Processor", `[{"Name":"First"}]`)         // fallback

// For QueryWMI calls — always exact class name, order irrelevant
runner.AddResponse("Win32_ComputerSystem", csJSON)
runner.AddResponse("Win32_ComputerSystemProduct", cspJSON)  // safe, no collision
```

See `test-failures-and-regressions.md` Regression 001 for the history of this decision.

---

## Snapshot Strategy

### What are Snapshots?

Snapshot tests generate HTML from a known-good JSON fixture and compare the output to a committed "golden" HTML file character-by-character. A diff means the HTML generation logic changed.

### Location

```
./src/testdata/snapshots/
```

### How Snapshots Work

```go
func TestSnapshot_T580_WWAN_Confirmed(t *testing.T) {
    root := loadFixture(t, "t580_wwan_confirmed.json")
    actual, err := html.Generate(root, html.GenerateOptions{})
    require.NoError(t, err)
    
    compareOrUpdateSnapshot(t, "t580_wwan_confirmed.html", actual)
}

func compareOrUpdateSnapshot(t *testing.T, name, actual string) {
    path := filepath.Join("testdata/snapshots", name)
    
    if *update {
        // Run with -update flag to regenerate
        require.NoError(t, os.WriteFile(path, []byte(actual), 0644))
        return
    }
    
    expected, err := os.ReadFile(path)
    require.NoError(t, err, "snapshot %s not found — run with -update to create", name)
    assert.Equal(t, string(expected), actual)
}

var update = flag.Bool("update", false, "update snapshot files")
```

### Updating Snapshots

When HTML generation logic intentionally changes:

```bash
cd ./src
go test ./internal/html/... -update
```

This regenerates all snapshot files. Review the diff before committing.

### Required Snapshots (Phase 4)

- `t580_wwan_confirmed.html` — T580 with confirmed WWAN modem
- `x1c9_no_wwan.html` — X1C9 absent WWAN, excellent condition
- `grade_excellent.html` — all-Excellent condition badge
- `grade_verygood.html` — VeryGood must render as "Very Good" with space
- `grade_good.html`
- `grade_fair.html`
- `grade_forparts.html` — ForParts override
- `storage_nvme.html` — title must say "NVMe SSD" not "HDD"
- `storage_sata.html` — title must say "SATA SSD"
- `storage_hdd.html` — title must say "HDD"
- `wwan_confirmed.html` — WWAN section shows confirmed modem
- `wwan_absent_capable.html` — chassis capable, no modem
- `wwan_unknown.html` — legacy imported, unknown status

---

## Regression Protection

### Required Test Pass Before Any Merge

These tests must pass on every pull request:

1. **Schema validation tests** — `./internal/schema/...`
   - All enum values validated
   - Required fields checked
   - RFC3339 timestamps validated

2. **WWAN detection tests** — `./internal/capture/wwan/...`
   - All 10 test cases from wwan-detection.md
   - False positive exclusions (GPS, Bluetooth)
   - Confidence level calculation

3. **Storage detection tests** — `./internal/capture/storage/...`
   - NVMe correctly detected as NVMe (Bug Fix 3 regression test)
   - SATA SSD correctly detected
   - HDD correctly detected

4. **HTML generation tests** — `./internal/html/...`
   - `TestGenerate_SubtitleNotEscaped` (Bug Fix 1)
   - `TestGenerate_VeryGoodGrade` (Bug Fix 2)
   - `TestGenerate_NVMeStorageLabel` (Bug Fix 3)
   - `TestGenerate_XSSEscape` (security)

5. **Integration tests** — `./tests/...`
   - All fixture files validate against schema
   - HTML generation succeeds for all fixtures

### Test Command

```bash
cd ./src
go test ./...
```

All tests must pass with zero failures on any platform.

---

## Future CI Strategy

### GitHub Actions (Planned)

```yaml
# .github/workflows/test.yml
name: Test
on: [push, pull_request]
jobs:
  test:
    strategy:
      matrix:
        os: [windows-latest, macos-latest]
        go: ['1.24']
    runs-on: ${{ matrix.os }}
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: ${{ matrix.go }}
      - run: go test ./...
        working-directory: ./src
      - run: go build ./cmd/inventory/
        working-directory: ./src
```

Key points:
- CI runs on Windows and macOS only — Linux is not a supported platform
- Tests must pass on both platforms
- The `runner_windows.go` is not compiled on macOS (build tag `//go:build windows`)
- The `MockRunner` (in `runner_mock.go`, no build tag) compiles on both platforms
- Hardware capture tests use only mock responses — no real WMI access in CI

### Coverage Thresholds (Planned)

- Critical packages (schema, wwan, storage, machine): 80%+ coverage
- HTML generator: 70%+ coverage
- Overall: 65%+ coverage

---

## How to Add a New Hardware Detector

Follow this pattern when adding a new hardware detection module:

### Step 1: Create the package

```
./src/internal/capture/{module}/
  detect.go        — detection logic, accepts PowerShellRunner
  detect_test.go   — unit tests with MockRunner
```

### Step 2: Add schema types

Add new fields or structs to `./src/internal/schema/types.go`. Add validation in `validate.go` if the field is required.

### Step 3: Write the detection function

```go
package mymodule

import (
    "github.com/repasscloud/inventory/internal/capture/powershell"
    "github.com/repasscloud/inventory/internal/schema"
)

func Detect(runner powershell.PowerShellRunner) (*schema.MyModuleInfo, error) {
    rows, err := runner.QueryWMI("Win32_MyClass",
        []string{"Field1", "Field2"},
        "", "")
    if err != nil {
        return nil, fmt.Errorf("Win32_MyClass query: %w", err)
    }
    // ... parse rows ...
    return &schema.MyModuleInfo{...}, nil
}
```

### Step 4: Write tests

```go
func TestDetect_TypicalCase(t *testing.T) {
    runner := powershell.NewMockRunner()
    runner.AddResponse("Win32_MyClass", `[{"Field1": "value1", "Field2": 42}]`)
    
    info, err := mymodule.Detect(runner)
    require.NoError(t, err)
    assert.Equal(t, "value1", info.Field1)
}
```

### Step 5: Add to orchestrator

In `./src/internal/capture/capture.go`, call the new detector in `Run()` and add the result to the `Hardware` struct.

### Step 6: Add a fixture file

Capture real WMI output from a Windows machine and save it to `./src/testdata/fixtures/wmi/`.

---

## Known Testing Limitations

1. **WWAN BIOS-disabled case**: Cannot be fully tested because the device simply doesn't appear in WMI. The test simulates it with ConfigManagerErrorCode=22.

2. **Screen size from EDID**: `WmiMonitorBasicDisplayParams` is only available on Windows. Screen size tests rely on fixture data.

3. **Battery WMI namespace**: `root\WMI` battery queries are highly machine-specific. Tests cover calculation logic but not full integration.

4. **netsh mbn parsing**: Output format varies across Windows versions. Test coverage is limited to the common case.

5. **Registry inspection**: Requires actual Windows registry. Mocked via script-pattern matching in `MockRunner`.
