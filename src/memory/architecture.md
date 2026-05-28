# Architecture

Phase 2 Design — 2026-05-28.
Replaces the Phase 1 draft.

---

## Scope Constraints

This system is intentionally narrow. Do not add abstraction for:

- Remote processing or networked workflows
- Linux hardware capture (not a target platform)
- GUI frontends or frontend/backend separation
- Plugin systems or RPC layers
- Event buses or service-oriented abstractions
- Speculative future platform support

**Cross-platform support applies only to:**
- Reading and writing JSON files
- Metadata enrichment (`inventory enrich`)
- HTML generation (`inventory generate`)

**Hardware capture is Windows-only — by design.**

The architecture is local-first, single-user, single-binary, with minimal moving parts.

---

## Overview

The new system is a single Go binary named `inventory` that replaces all three legacy tools:
- `PcDumpTool` (hardware capture)
- `PcInventoryTool` (identity capture prototype)
- `eBayListingGenerator` (JSON-to-HTML listing generator)

The binary has two operational modes:
- **Capture mode**: Windows-only. Requires Administrator privileges. Collects hardware data via WMI/PowerShell, prompts operator for condition, writes JSON.
- **Generate/Enrich mode**: Windows and macOS. Reads JSON, enriches from local metadata cache, generates HTML. No admin required, no WMI access.

This split is important: listing generation does not require running on the target machine and works on a MacBook used for office work.

---

## CLI Structure

```
inventory capture
    Capture hardware data on this machine.
    Requires Windows + Administrator.
    Prompts operator for condition grades.
    Writes {serial}.json to current directory.
    Warns if model not found in metadata catalog.

    Flags:
      --out <path>           Override output file path
      --skip-condition       Skip interactive condition prompts (sets all to "Unknown")
      --no-enrich            Do not attempt metadata enrichment after capture

inventory generate [input.json]
    Generate an eBay HTML listing from a JSON file.
    Reads from stdin if no file specified.
    Writes {serial}.html alongside the JSON file by default.

    Flags:
      --out <path>           Override output HTML file path
      --template <path>      Use custom HTML template file instead of embedded

inventory validate [input.json]
    Validate a JSON file against the schema.
    Prints field-level errors. Exits non-zero if invalid.

inventory enrich [input.json]
    Fetch metadata from GitHub catalog and merge into JSON.
    Updates metadata section and wwan.wwanCapableChassisKnown.
    Writes enriched JSON in-place (or to --out).

    Flags:
      --out <path>           Write enriched JSON to different file
      --catalog <path>       Use a local catalog file instead of GitHub

inventory inspect
    Show current machine identity and metadata match.
    Does not write JSON. Does not require full capture.
    Prints: manufacturer, model, SKU, serial, config entry if found.
    Shows WWAN detection summary.

    Flags:
      --json                 Output as JSON instead of human-readable

inventory migrate-legacy --dir <path>
    Import legacy TXT-file captures to new JSON format.
    Processes all {serial}.txt / {serial}_compact.txt / {serial}_normalized.txt
    triplets found under <path>.

    Flags:
      --dir <path>           Required. Directory containing TXT files.
      --out <dir>            Output directory for JSON files (default: same as input)
      --continue-on-error    Do not abort on first parse failure

inventory sync-metadata
    Download the latest config.json from GitHub and update local cache.

    Flags:
      --repo <owner/repo>    GitHub repository (default from config)
      --token <token>        GitHub token (default from GITHUB_TOKEN env)
      --cache <path>         Override local cache path
```

---

## Go Module and Package Structure

```
./src/
  go.mod                          -- module: github.com/repasscloud/inventory
  go.sum
  cmd/
    inventory/
      main.go                     -- os.Args → cobra root command → Execute()
  internal/
    capture/                      -- Hardware capture subsystem (Windows-specific build tags)
      capture.go                  -- CaptureResult type, Capture() dispatch entry
      admin.go                    -- IsAdmin() check, EnsureAdmin() helper
      cpu/
        cpu.go                    -- CPU capture via WMI (Win32_Processor)
        cpu_test.go
      ram/
        ram.go                    -- RAM capture via WMI (Win32_PhysicalMemory)
        ram_test.go
      storage/
        storage.go                -- Disk capture via Win32_DiskDrive + MSFT_PhysicalDisk
        storage_test.go
      gpu/
        gpu.go                    -- GPU capture via Win32_VideoController
        gpu_test.go
      display/
        display.go                -- Display capture via WmiMonitorBasicDisplayParams + Win32_VideoController
        display_test.go
      battery/
        battery.go                -- Battery capture via root\WMI namespace
        battery_test.go
      network/
        wifi.go                   -- Wi-Fi adapter capture
        bluetooth.go              -- Bluetooth detection
        ethernet.go               -- Ethernet adapter capture
        network_test.go
      wwan/
        wwan.go                   -- WWANResult type, Detect() entry point
        pnp.go                    -- Win32_PnPEntity queries
        netadapter.go             -- Win32_NetworkAdapter + Get-NetAdapter
        netsh.go                  -- netsh mbn parser
        registry.go               -- Registry inspection
        simslot.go                -- SIM slot via SmartCardReader
        mbapi.go                  -- Mobile Broadband API wrapper
        vendors.go                -- Known WWAN vendor ID + name pattern lists
        confidence.go             -- Confidence level calculation logic
        wwan_test.go
      features/
        features.go               -- Fingerprint, backlight, NFC, touchscreen, webcam
        features_test.go
      identity/
        identity.go               -- SystemSKUNumber, serial, model (Win32_ComputerSystem + fallbacks)
        identity_test.go
      os/
        os.go                     -- Windows OS info from registry
        os_test.go
      powershell/
        runner.go                 -- PowerShell subprocess runner (interface + real impl)
        mock_runner.go            -- Mock runner for testing
    condition/
      condition.go                -- Condition struct + grade calculation
      prompt.go                   -- Interactive CLI condition prompting
      condition_test.go
    schema/
      schema.go                   -- All JSON struct types (MachineCapture, WWANResult, etc.)
      validate.go                 -- Schema validation (required fields, enum values)
      schema_test.go
    enrichment/
      enrichment.go               -- Metadata enrichment logic
      catalog.go                  -- Load + resolve config.json catalog
      github.go                   -- GitHub API download (raw content)
      cache.go                    -- Local metadata cache (TTL-based)
      enrichment_test.go
    html/
      html.go                     -- HTML generator entry point: JSON → HTML
      sections.go                 -- Individual section renderers (BuildCPU, BuildWWAN, etc.)
      headline.go                 -- Title + subtitle generation (HeadlineBuilder)
      grading.go                  -- Condition grade display label + color lookup
      template.go                 -- Template token replacement engine
      html_test.go
    html/templates/
      default.html                -- Embedded eBay listing HTML template (go:embed)
    migration/
      migration.go                -- migrate-legacy entry point
      txtparser.go                -- Three-TXT-file parser (port of legacy parsers)
      iniparser.go                -- INI section parser (port of IniFile.cs)
      migration_test.go
    platform/
      platform.go                 -- OS detection, GOOS checks
      admin_windows.go            -- Windows admin guard (build tag: windows)
      admin_stub.go               -- Stub for non-Windows (build tag: !windows)
  testdata/
    fixtures/
      20L9001MUS_confirmed_wwan.json    -- T580 with WWAN confirmed
      20XW001CAU_no_wwan.json           -- X1C9 without WWAN
      20T0003FAU_chassis_only.json      -- T14s Gen1 chassis-capable, no modem
      legacy_import_unknown_wwan.json   -- Legacy-migrated, unknown WWAN
      20L9001MUS_excellent.json         -- T580 excellent condition
      20L9001MUS_for_parts.json         -- T580 for parts
    legacy_txt/
      PF26X6RQ.txt
      PF26X6RQ_compact.txt
      PF26X6RQ_normalized.txt
    snapshots/
      20L9001MUS_confirmed_wwan.html    -- Expected HTML output snapshot
      20XW001CAU_no_wwan.html
  tests/
    integration/
      pipeline_test.go          -- End-to-end: capture fixture → enrich → generate → compare HTML
      migration_test.go         -- Legacy TXT import roundtrip
```

---

## Data Flow

### Capture Flow

```
inventory capture
    |
    v
[admin check]
    |
    v
[identity.Capture()]       Win32_ComputerSystem.SystemSKUNumber → machine.*
    |
    v
[cpu.Capture()]            Win32_Processor → hardware.cpu
    |
    v
[ram.Capture()]            Win32_PhysicalMemory → hardware.ram
    |
    v
[storage.Capture()]        Win32_DiskDrive + MSFT_PhysicalDisk → hardware.storage
    |
    v
[gpu.Capture()]            Win32_VideoController → hardware.gpus
    |
    v
[display.Capture()]        WmiMonitorBasicDisplayParams + Win32_VideoController → hardware.display
    |
    v
[network.Capture()]        Win32_NetworkAdapter → hardware.wifi + bluetooth + ethernet
    |
    v
[wwan.Detect()]            Multi-method detection → wwan.*
    |
    v
[battery.Capture()]        root\WMI BatteryStaticData → hardware.battery
    |
    v
[features.Capture()]       Win32_PnPEntity searches → hardware.features + hardware.webcam
    |
    v
[os.Capture()]             Registry HKLM\...\CurrentVersion → os.*
    |
    v
[enrichment.Enrich()]      Config catalog lookup → metadata.*  (PSREF warning if missing)
    |
    v
[condition.Prompt()]       Interactive operator input → condition.*
    |
    v
[schema.Validate()]        Check required fields populated
    |
    v
Write {serial}.json
```

### Generate Flow

```
inventory generate input.json
    |
    v
[schema.Validate(input)]
    |
    v
[enrichment.Enrich(input)]   (if metadata not yet populated)
    |
    v
[html.Generate(input)]
    |-- headline.BuildTitle()     → listing.title
    |-- headline.BuildSubtitle()  → listing.subtitle
    |-- sections.BuildHighlights()
    |-- sections.BuildSpecs()
    |-- sections.BuildWifi()
    |-- sections.BuildDisplay()
    |-- sections.BuildBattery()
    |-- sections.BuildWWAN()      ← NEW: uses wwan.* not just metadata
    |-- sections.BuildPorts()
    |-- sections.BuildIncluded()
    |-- sections.BuildNotes()
    |-- sections.BuildCondition()
    |
    v
[template.Apply(tokens)]     Token substitution into default.html
    |
    v
Write {serial}.html
```

### Enrich Flow

```
inventory enrich input.json
    |
    v
[catalog.Load()]             Local cache or GitHub download
    |
    v
[catalog.Resolve(systemSKUNumber)]
    |-- Found → populate metadata.*, wwan.wwanCapableChassisKnown
    |-- Not found → print PSREF warning, set metadata.modelFound = false
    |
    v
[cache.Save()]               Update local cache if downloaded from GitHub
    |
    v
Write enriched JSON
```

### Migration Flow

```
inventory migrate-legacy --dir ./INST
    |
    v
Scan for {serial}.txt, {serial}_compact.txt, {serial}_normalized.txt triplets
    |
    v
For each triplet:
    [txtparser.ParseFull()]         INI sections → cpu, ram, storage, gpu, wifi
    [txtparser.ParseCompact()]      key: value → summary fields
    [txtparser.ParseNormalized()]   key: value → battery, display, etc.
    [catalog.Resolve()]             modelCode → metadata
    |
    v
Build MachineCapture struct with:
    - wwan.wwanConfidence = "unknown"
    - wwan.wwanNotes = "Imported from legacy TXT. Run 'inventory enrich' to detect WWAN."
    - tool.capturedBy = "migrate-legacy"
    |
    v
Write {serial}.json
```

---

## Key Design Decisions

### 1. Go over C#

Single static binary, no runtime required. Cross-compiles natively for `windows/amd64`, `darwin/arm64`, `darwin/amd64`. Distribution is one file copy. Build tags (`//go:build windows`) handle platform-specific code cleanly. Testing is straightforward.

### 2. PowerShell for WMI (not CGO or native WMI bindings)

Three options were evaluated:

| Option | Pros | Cons |
|--------|------|------|
| `go-ole` + `go-wmi` | Pure Go, no external process | Complex CGO setup, Windows-only at compile time, limited community maintenance |
| `wmic` CLI | Simple, ships with Windows | Deprecated in Windows 11, output format brittle, XML parsing needed |
| `powershell.exe -Command "... \| ConvertTo-Json"` | Structured JSON output, access to modern APIs, widely used | Subprocess startup time (~100ms per invocation) |

**Decision: PowerShell with JSON output.** The startup cost is acceptable for a once-per-capture workflow. JSON output is clean and maps directly to Go structs. This approach is already proven in the legacy detection rationale.

All PowerShell queries use `-NonInteractive -NoProfile -ExecutionPolicy Bypass` flags to minimize startup time and avoid profile interference.

### 3. Interface for PowerShell Runner (Testability)

The `PowerShellRunner` interface allows injecting mock responses in tests without real WMI access. Every capture module takes a `PowerShellRunner` parameter. This is the core testability mechanism.

```go
type PowerShellRunner interface {
    Run(script string) ([]byte, error)
}
```

Tests use `MockRunner` with prerecorded JSON responses from real Windows machines.

### 4. JSON-First: The JSON File is the Primary Artifact

The JSON file is the source of truth. HTML is always generated from JSON, never the other way around. Operators edit JSON before HTML generation (e.g. to enable/disable ports, add notes).

This is cleaner than the legacy approach where operators edited the JSON but the bugs were patched in shell post-processing.

### 5. Templates Embedded via go:embed

The HTML template (`default.html`) is embedded in the binary at compile time:

```go
//go:embed templates/default.html
var defaultTemplate string
```

No external file dependencies at runtime. The `--template` flag allows overriding for custom templates.

### 6. Schema Versioning from Day One

All JSON output includes `schemaVersion: 1`. When breaking changes are made, the version increments. The `schema.Validate()` function checks the version and can apply migration logic or report a mismatch.

### 7. Platform Dispatch via Build Tags

Capture code is Windows-specific. Build tags keep platform-specific code isolated:

```go
// internal/platform/admin_windows.go
//go:build windows
package platform

func IsAdmin() bool {
    // Windows-specific syscall — real implementation
}
```

```go
// internal/platform/admin_stub.go
//go:build !windows
package platform

func IsAdmin() bool {
    // macOS stub — generate/enrich commands don't need admin
    return true
}
```

The `//go:build !windows` stub exists only to allow `inventory generate` and `inventory enrich` to compile on macOS. It is not a "macOS capture" path — hardware capture commands guard themselves with a Windows-only check and exit early on non-Windows platforms with a clear error message.

There is no Linux build target.

### 8. Local Metadata Cache with TTL

GitHub API calls are rate-limited and slow. The catalog is cached locally at `~/.inventory/metadata.json` (or `%USERPROFILE%\.inventory\metadata.json` on Windows). Default TTL: 24 hours. `inventory sync-metadata` forces a refresh.

### 9. WWAN as Dual-Source (Runtime + Metadata)

WWAN information comes from two sources that are combined:
- Runtime detection: `wwan.wwanModemDetected`, `wwan.wwanDevices`, `wwan.wwanConfidence`
- Metadata enrichment: `wwan.wwanCapableChassisKnown` (from PSREF config)

The HTML generator uses both to render the most accurate WWAN section possible.

### 10. No `os.Exit()` in Library Code (Fix for Legacy Antipattern)

Legacy `ModelCatalog.ResolveOrFail()` calls `Environment.Exit(1)` directly, making it untestable. In the new Go code: all functions return `(result, error)`. Command handlers check errors and call `os.Exit` only at the `main()` level. This is standard Go practice.

### 11. Three Legacy HTML Bugs Fixed by Design

All three known HTML generation bugs from the legacy system are eliminated at the architecture level:

**Bug 1: Double `&bull;` encoding**
- Root cause: `HeadlineBuilder.BuildSubtitle()` used `string.Join(" &bull; ", bits)` but `Html.Escape()` then escaped the `&` to `&amp;`.
- Fix: In `headline.BuildSubtitle()`, the subtitle string is constructed with raw HTML entities. The template engine has a designated "raw HTML" insertion path for the subtitle token that does NOT HTML-escape the value. All other user-supplied data goes through HTML escaping. The distinction is type-level, not post-processing.

**Bug 2: `VeryGood` without space**
- Root cause: `ConditionGrade.VeryGood` enum serialized as string `"VeryGood"` and was used directly in HTML output.
- Fix: The JSON schema stores `"VeryGood"` as the machine-readable key. A display label lookup table in `html/grading.go` maps this to `"Very Good"` for all human-facing output. This mapping is tested explicitly.

**Bug 3: HDD label hardcoded**
- Root cause: `HeadlineBuilder.BuildTitle()` always appended `HDD` regardless of `storage.primary.interface`.
- Fix: `schema.go` defines `busType` as a typed enum. `headline.BuildTitle()` maps `"NVMe"` → `"NVMe SSD"`, `"SATA"` → `"SATA SSD"`, `"HDD"` → `"HDD"`, `"Unknown"` → `"SSD"`. Tested with all enum values.

---

## Metadata Enrichment Flow

```
enrichment.Enrich(machineCapture, options)
    |
    v
1. Check cache: is local cache file fresh? (within TTL)
   - Yes: load catalog from cache
   - No: download from GitHub raw URL → save to cache
    |
    v
2. Look up machineCapture.machine.systemSKUNumber in catalog
   - Found:
       metadata.modelFound = true
       metadata.modelGenericName = ...
       metadata.yearOfRelease = ...
       metadata.screenBrightnessNits = ...
       metadata.dimensions = ...
       metadata.weight = ...
       metadata.ports = ...
       metadata.wwanCapableChassisKnown = (has Nano-SIM slot in ports) || explicit flag
       wwan.wwanCapableChassisKnown = same value (mirrored)
    |
   - Not found:
       metadata.modelFound = false
       Print PSREF warning to stderr:

       WARNING:
       No metadata found for machine type {systemSKUNumber}.

       Please retrieve specifications from Lenovo PSREF and add a metadata entry.

       Detected:
         Model:        {machine.model}
         Machine type: {machine.machineType}
         Serial:       {machine.serial}

       PSREF URL (approximate):
         https://psref.lenovo.com/syspool/Sys/PDF/ThinkPad/ThinkPad_{family}/ThinkPad_{family}_Spec.PDF
    |
    v
3. Return enriched machineCapture
```

---

## Test Strategy

### Unit Tests (per module)

Every capture module has unit tests with mock PowerShell responses.

| Module | Test file | What is tested |
|--------|-----------|---------------|
| identity | `identity_test.go` | SKU normalization, OEM placeholder removal, fallback chain |
| cpu | `cpu_test.go` | CPU name cleanup (Intel(R) → Intel, Core(TM) → Core) |
| ram | `ram_test.go` | GiB → GB normalization, module count, total calculation |
| storage | `storage_test.go` | busType detection (NVMe/SATA/HDD), sizeGB normalization |
| display | `display_test.go` | Screen size from EDID mm values, resolution parsing |
| battery | `battery_test.go` | healthPct calculation, mWh parsing |
| wwan | `wwan_test.go` | See wwan-detection.md test cases (10 required) |
| features | `features_test.go` | Fingerprint/backlight detection from PnP device lists |
| condition | `condition_test.go` | Grade calculation (worst-part logic), ForParts override |
| enrichment | `enrichment_test.go` | Cache hit/miss, model found/not-found, PSREF warning |

### Schema Validation Tests

```
testdata/fixtures/*.json  ← known-good and known-bad fixture files
```

Tests verify:
- All required fields present
- Enum values valid (`busType`, `wwanConfidence`, `condition.grade`, `skuSource`)
- `schemaVersion = 1`
- `capturedAt` is valid RFC3339
- `wwan.wwanDevices` is array (not null) when `wwanModemDetected = false`

### HTML Snapshot Tests

```
testdata/snapshots/*.html  ← committed expected HTML outputs
```

Tests generate HTML from known JSON fixture → compare to snapshot file character-by-character.

Snapshot update workflow: run `go test -update` to regenerate snapshots.

Required snapshots:
- `20L9001MUS_confirmed_wwan.html` — T580 with confirmed WWAN modem
- `20XW001CAU_no_wwan.html` — X1C9 absent WWAN, excellent condition
- `grade_excellent.html` — all-Excellent condition badge
- `grade_verygood.html` — VeryGood (must render as "Very Good" with space)
- `grade_good.html`
- `grade_fair.html`
- `grade_forparts.html` — ForParts override
- `storage_nvme.html` — title must say "NVMe SSD" not "HDD"
- `storage_sata.html` — title must say "SATA SSD"
- `storage_hdd.html` — title must say "HDD"
- `wwan_confirmed.html` — WWAN section shows confirmed modem
- `wwan_absent_capable.html` — chassis capable, no modem
- `wwan_unknown.html` — legacy imported, unknown status

### Integration Tests

`tests/integration/pipeline_test.go`:
1. Load `testdata/fixtures/20L9001MUS_confirmed_wwan.json`
2. Run `enrichment.Enrich()` with local test catalog
3. Run `html.Generate()`
4. Compare output to `testdata/snapshots/20L9001MUS_confirmed_wwan.html`
5. Assert zero diff

`tests/integration/migration_test.go`:
1. Load `testdata/legacy_txt/PF26X6RQ.txt` triplet
2. Run `migration.Migrate()`
3. Validate output JSON against schema
4. Assert `wwan.wwanConfidence = "unknown"` (not false — unknown because detection was not run)
5. Assert `machine.systemSKUNumber` = expected SKU from TXT content

---

## HTML Generation: WWAN Section (Redesigned)

The legacy `BuildMobileData()` section only reported model-level capability. The new section has three distinct rendering paths based on `wwan.*` fields:

**Path A — Modem confirmed present:**
```
Mobile Data (LTE/WWAN)
  WWAN modem:       Sierra Wireless EM7455 LTE-A (confirmed)
  SIM slot:         Present
  SIM inserted:     No
  Network:          LTE / 4G
  Note: This unit has a WWAN modem installed and is LTE-capable.
        A compatible Nano-SIM is required for mobile data.
```

**Path B — Chassis capable, no modem:**
```
Mobile Data (WWAN)
  WWAN modem:       Not installed
  Chassis support:  This model series supports WWAN (PSREF confirmed)
  Note: This unit does not have a WWAN card installed.
        A WWAN modem, antennas, and SIM tray may be required.
        WWAN / SIM support is model-dependent.
```

**Path C — Not detected, metadata inconclusive:**
```
Mobile Data
  WWAN:             Not detected
  Note: No mobile broadband hardware was detected on this unit.
```

**Path D — Legacy imported (unknown):**
```
Mobile Data
  WWAN:             Unknown (legacy import — detection not performed)
  Note: WWAN status was not determined during capture.
        Run 'inventory enrich' on the active unit to detect.
```

Section is omitted only if: `wwanConfidence = "absent"` AND `wwanCapableChassisKnown = false` (model definitely has no WWAN option and none was found).

---

## Shipping Configuration (Fix for Legacy Inconsistency)

The legacy template hardcoded `$10 Express Post` while `run-html.zsh` patched it to `$23`. This is now resolved: shipping options are stored in `listing.shipping.*` fields in the JSON.

Default values applied by the generator if not set:
```json
"shipping": {
  "freePostLabel": "Free Parcel Post (Australia Post)",
  "expressPostLabel": "Express Post (Australia Post)",
  "expressPostFeeAUD": 23.00,
  "localPickupAvailable": true,
  "localPickupLocation": "Newtown, NSW"
}
```

The operator can override before running `inventory generate`. The template uses these values, not hardcoded strings.

---

## External Dependencies (Minimal)

| Dependency | Purpose | Notes |
|------------|---------|-------|
| `github.com/spf13/cobra` | CLI argument parsing | Standard Go CLI library |
| Standard library only | Everything else | JSON, HTTP, os/exec, embed, testing |

No CGO. No C dependencies. Single static binary.

The GitHub API client uses only `net/http` from the standard library (no SDK required). The embedded template is a single HTML file compiled into the binary. No runtime file system dependencies.

---

## Migration Strategy Summary

### Phase 1 (COMPLETE): Discovery
All legacy tools read, documented, and business logic extracted.

### Phase 2 (IN PROGRESS): Data Model + Architecture Design
Canonical JSON schema designed. WWAN detection strategy written. Architecture documented. Directory structure defined. Test strategy defined.

Deliverables: `data-model.md`, `wwan-detection.md`, `architecture.md` (this file), `todo.md` (updated).

### Phase 3: Hardware Capture (Windows)
Build the Go module. Implement CLI. Implement all capture modules (Windows-only). Implement WWAN detection. Implement condition prompts. Write unit tests. Output verified JSON.

### Phase 4: HTML Generation
Port rendering logic from C# to Go. Embed template. Fix all three known bugs. Write snapshot tests. Implement validate, enrich, generate commands. Verify generate/enrich compile and run on macOS.

### Phase 5: Migration + Cleanup
Implement `migrate-legacy`. Implement `sync-metadata`. Deprecate legacy tools. Final validation against all known model configs.
