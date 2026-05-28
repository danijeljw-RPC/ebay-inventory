# TODO

---

## Phase 1 — Discovery [COMPLETE]

- [x] Inspect all legacy directories
- [x] Read all source files (PcDumpTool, PcInventoryTool, eBayListingGenerator)
- [x] Read all config files (config.json, lenovo_psref_enriched.json)
- [x] Read all JSON schemas (pcspecconfig.schema.json)
- [x] Read all HTML templates (default.html)
- [x] Read all shell scripts (.zsh)
- [x] Document all legacy findings (legacy-findings.md)
- [x] Document architecture overview (architecture.md — Phase 1 draft)
- [x] Document data model (data-model.md — Phase 1 draft)
- [x] Document hardware detection approach (hardware-detection.md)
- [x] Document HTML generation (html-generation.md)
- [x] Create ./src and ./src/memory directory structure

---

## Phase 2 — Data Model Design [IN PROGRESS]

- [x] Design complete unified JSON schema (data-model.md — full replacement)
  - [x] Top-level versioned envelope (`schemaVersion`, `tool`, `capturedAt`)
  - [x] `machine` struct (systemSKUNumber as canonical ID, machineType, skuSource, family)
  - [x] `hardware` struct (cpu/ram/gpus/storage/display/wifi/bluetooth/ethernet/battery/webcam/features)
  - [x] `os` struct (product/displayVersion/build/ubr/shortName)
  - [x] `wwan` struct (top-level, not under hardware — see below)
  - [x] `condition` struct (grade/forPartsNotWorking/note/parts, capturedAt)
  - [x] `metadata` struct (enrichedAt, source, modelFound, PSREF fields, wwanCapableChassisKnown)
  - [x] `listing` struct (title/subtitle/included/notes/shipping/generatedAt/htmlPath)
- [x] Design full WWAN schema section (wwan-detection.md — new document)
  - [x] `wwanCapableChassisKnown` — from PSREF metadata
  - [x] `wwanAntennasDetected` — physical antenna evidence
  - [x] `wwanModemDetected` — actual runtime detection result
  - [x] `wwanSimSlotPresent` / `wwanSimInserted` — SIM state
  - [x] `wwanDevices[]` — array with per-device vendorId, productId, detectionMethod, confidenceLevel
  - [x] `wwanConfidence` — enum: confirmed/likely/possible/unknown/absent
  - [x] `wwanOverride` — operator override with reason + timestamp
  - [x] `wwanNotes` — free text
- [x] Write complete JSON examples (data-model.md)
  - [x] Example 1: Confirmed WWAN (Sierra Wireless EM7455)
  - [x] Example 2: No WWAN detected
  - [x] Example 3: WWAN-capable chassis, no card installed
  - [x] Example 4: Legacy-imported, unknown WWAN status
- [x] Document legacy compatibility (all 15 model entries from config.json mapped)
- [x] Document three legacy HTML bugs as fixed-by-design
- [x] Design full architecture (architecture.md — full replacement)
  - [x] CLI command structure (capture/generate/validate/enrich/inspect/migrate-legacy/sync-metadata)
  - [x] Go module/package structure (cmd/, internal/, testdata/, tests/)
  - [x] Data flow diagrams (capture, generate, enrich, migration)
  - [x] Key design decisions documented (PowerShell-over-CGO, interface testability, etc.)
  - [x] WWAN HTML section — three rendering paths A/B/C/D
  - [x] Shipping configuration fix documented
  - [x] Test strategy (unit/snapshot/integration)
- [x] Write WWAN detection strategy (wwan-detection.md — new document)
  - [x] WMI sources documented (Win32_PnPEntity, Win32_NetworkAdapter, SmartCardReader, etc.)
  - [x] PowerShell commands listed
  - [x] PCI/USB vendor IDs documented (Sierra, Fibocom, Qualcomm, etc.)
  - [x] Registry keys documented
  - [x] Mobile Broadband API usage
  - [x] Lenovo-specific behavior (known modem part numbers, empty slot detection)
  - [x] Confidence level definitions (confirmed/likely/possible/unknown/absent)
  - [x] False positive risks (Bluetooth, GPS, integrated modems, virtual adapters)
  - [x] False negative risks (BIOS-disabled, no driver, radio off)
  - [x] Edge cases documented
  - [x] Detection algorithm pseudocode
  - [x] Go implementation notes (PowerShell runner interface, regex patterns, package structure)
- [x] Update todo.md (this file)

### Phase 2 Remaining
- [ ] Create `./src/testdata/fixtures/` directory with example JSON files
  - [ ] `20L9001MUS_confirmed_wwan.json` — T580 with Sierra Wireless EM7455
  - [ ] `20XW001CAU_no_wwan.json` — X1C9 without WWAN (absent, chassis capable)
  - [ ] `20T0003FAU_chassis_only.json` — T14s Gen1 chassis-capable, no modem
  - [ ] `legacy_import_unknown_wwan.json` — T590 migrated from TXT, unknown WWAN
  - [ ] `20L9001MUS_excellent.json` — T580 excellent condition (all parts Excellent)
  - [ ] `20L9001MUS_for_parts.json` — T580 ForParts override
- [ ] Create `./src/testdata/legacy_txt/` with sample TXT triplets for migration testing

---

## Phase 3 — Hardware Capture (Windows) [IN PROGRESS — Phase 3A-K complete]

### Phase 3A — Scaffold [COMPLETE]
- [x] Set up Go module (`go.mod` with cobra, zap, testify)
- [x] Create full directory structure (cmd/, internal/, testdata/, tests/)
- [x] Create `go.mod` (run `go mod tidy` to populate `go.sum`)

### Phase 3B — Schema Types [COMPLETE]
- [x] Implement `internal/schema/types.go` (all Go structs)
  - [x] All enum types (BusType, ConditionGrade, WWANConfidence, SKUSource, etc.)
  - [x] ListingRoot, ToolInfo, MachineInfo, Hardware, WWANInfo, Condition, Metadata, Listing
  - [x] WWANDevice, WWANOverride, ShippingInfo, DefaultShipping()
- [x] Implement `internal/schema/validate.go` (Validate function)
- [x] Implement `internal/schema/validate_test.go` (full test coverage)

### Phase 3C — PowerShellRunner [COMPLETE]
- [x] Implement `internal/capture/powershell/runner.go` (interface + helpers)
- [x] Implement `internal/capture/powershell/runner_windows.go` (real impl, build tag: windows)
- [x] Implement `internal/capture/powershell/runner_mock.go` (mock, no build tag)
- [x] Implement `internal/capture/powershell/runner_test.go`

### Phase 3D — WWAN Detection [COMPLETE]
- [x] Implement `internal/capture/wwan/vendors.go` (vendor IDs, name patterns, exclusions)
- [x] Implement `internal/capture/wwan/detect.go` (full 7-step algorithm)
- [x] Implement `internal/capture/wwan/detect_test.go` (10 test cases)
- [x] Implement `internal/capture/wwan/fixtures_test.go` (fixture loading helpers)
- [x] Implement `internal/capture/wwan/detect_fixture_test.go` (real fixture tests)

### Phase 3E — Machine Identity [COMPLETE]
- [x] Implement `internal/capture/machine/detect.go` (SKU fallback chain, OS detection)
- [x] Implement `internal/capture/machine/detect_test.go`

### Phase 3F — Storage Detection [COMPLETE]
- [x] Implement `internal/capture/storage/detect.go` (NVMe/SATA/HDD/USB detection, bug fix 3)
- [x] Implement `internal/capture/storage/detect_test.go`

### Phase 3G — WMI Fixtures [COMPLETE]
- [x] `pnpentity_wwan_present.json` — Sierra Wireless EM7455
- [x] `pnpentity_no_wwan.json` — no modem, no false positives
- [x] `pnpentity_wwan_disabled.json` — device disabled (error code 22)
- [x] `networkadapter_wwan.json` — Win32_NetworkAdapter mobile broadband
- [x] `networkadapter_no_wwan.json` — typical adapters only
- [x] `win32_computersystem_t580.json` — ThinkPad T580 identity
- [x] `win32_processor_i7.json` — Intel i7-8550U
- [x] `win32_physicalmemory_16gb.json` — 2x 8GB DDR4
- [x] `win32_diskdrive_nvme.json` — Samsung NVMe SSD
- [x] `win32_diskdrive_hdd.json` — Seagate HDD
- [x] `win32_videocontroller_intel.json` — Intel UHD 620

### Phase 3H — Sample Capture Files [COMPLETE]
- [x] `t580_wwan_confirmed.json` — full T580 with Sierra Wireless EM7455
- [x] `t580_no_wwan.json` — T580 without WWAN
- [x] `t480_chassis_capable.json` — T480, WWAN slot empty
- [x] `legacy_import_example.json` — old eBayListingGenerator format

### Phase 3I — Tests [COMPLETE]
- [x] WWAN detection tests (10 cases + fixture-based)
- [x] Machine detection tests
- [x] Storage detection tests (including legacy bug regression)
- [x] Schema validation tests
- [x] PowerShell mock runner tests
- [x] CPU detection tests
- [x] RAM detection tests
- [x] Display detection tests
- [x] Condition prompt tests
- [x] Migration tests
- [x] Integration tests

### Phase 3J — Testing Strategy [COMPLETE]
- [x] Create `src/memory/testing-strategy.md`

### Phase 3K — CLI Skeleton [COMPLETE]
- [x] `cmd/inventory/main.go`
- [x] `cmd/inventory/root.go` (cobra + logging setup)
- [x] `cmd/inventory/capture.go` (skeleton)
- [x] `cmd/inventory/generate.go` (skeleton)
- [x] `cmd/inventory/validate.go` (FULLY IMPLEMENTED)
- [x] `cmd/inventory/enrich.go` (skeleton)
- [x] `cmd/inventory/inspect.go` (FULLY IMPLEMENTED)
- [x] `cmd/inventory/migrate.go` (skeleton)

### Phase 3 Remaining Tasks
- [ ] `internal/capture/capture.go` — wire up all capture modules once GPU/Network/Battery/Features are implemented
- [ ] GPU detection (`internal/capture/gpu/` — TODO stub)
- [ ] WiFi/Bluetooth/Ethernet detection (`internal/capture/network/`)
- [ ] Battery detection (`internal/capture/battery/`)
- [ ] Features detection (`internal/capture/features/` — fingerprint, backlight, NFC, touchscreen, webcam)
- [ ] OS detection via registry (HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion)
- [ ] Enrichment catalog (`internal/enrichment/catalog.go` — config.json parser)
- [ ] Enrichment orchestrator (`internal/enrichment/enrichment.go`)
- [ ] Wire `inventory capture` command end-to-end
- [ ] Wire `inventory generate` command end-to-end
- [ ] Wire `inventory enrich` command end-to-end
- [ ] Platform admin check (`internal/platform/admin_windows.go`)
- [ ] Run `go mod tidy` to populate `go.sum` (requires Go installed)
- [ ] Test on a real Windows machine with ThinkPad hardware

---

### ORIGINAL Phase 3 Tasks (for reference)
- [ ] Implement `internal/platform/admin_windows.go` (IsAdmin via syscall)
- [ ] Implement `internal/schema/schema.go` (all struct types)
- [ ] Implement `internal/schema/validate.go` (required field validation)
- [ ] Implement `internal/capture/identity/identity.go`
  - [ ] SystemSKUNumber (primary) + 3 fallbacks from PcInventoryTool pattern
  - [ ] OEM placeholder normalization ("System Product Name", "To Be Filled By O.E.M.", "Default string")
  - [ ] machineType = first 4 chars of systemSKUNumber
  - [ ] skuSource recording
  - [ ] Unit tests: fallback chain, normalization, 4-char vs 10-char SKU
- [ ] Implement `internal/capture/cpu/cpu.go`
  - [ ] Win32_Processor: Name, NumberOfCores, NumberOfLogicalProcessors, MaxClockSpeed
  - [ ] CPU name cleanup (remove Intel(R), replace Core(TM), remove CPU suffix, collapse spaces)
  - [ ] Unit tests: name normalization cases
- [ ] Implement `internal/capture/ram/ram.go`
  - [ ] Win32_PhysicalMemory: per-module details
  - [ ] totalGiB sum + readableGB normalization
  - [ ] Unit tests: size normalization table
- [ ] Implement `internal/capture/storage/storage.go`
  - [ ] Win32_DiskDrive for model + size
  - [ ] MSFT_PhysicalDisk (Storage namespace) for BusType + MediaType
  - [ ] busType enum (NVMe/SATA/HDD/USB/Unknown)
  - [ ] sizeGB normalization
  - [ ] systemDrive via Win32_LogicalDisk
  - [ ] Unit tests: busType detection, NVMe vs SATA, sizeGB normalization
- [ ] Implement `internal/capture/gpu/gpu.go`
  - [ ] Win32_VideoController: Name, DriverVersion, AdapterRAM
  - [ ] isIntegrated heuristic (Intel/AMD iGPU vs NVIDIA/AMD discrete)
  - [ ] Unit tests: multi-GPU detection, integrated flag
- [ ] Implement `internal/capture/display/display.go`
  - [ ] WmiMonitorBasicDisplayParams (root\WMI): physical size in cm → compute inches
  - [ ] Win32_VideoController: resolution + refresh rate
  - [ ] HID multitouch detection for isTouchscreen
  - [ ] Unit tests: inch calculation from mm, resolution parsing
- [ ] Implement `internal/capture/battery/battery.go`
  - [ ] root\WMI: BatteryStaticData.DesignedCapacity, BatteryFullChargedCapacity.FullChargedCapacity, BatteryCycleCount.CycleCount
  - [ ] healthPct = (fullCharge / design) * 100
  - [ ] Unit tests: healthPct calculation, missing battery (desktop)
- [ ] Implement `internal/capture/network/wifi.go`
  - [ ] Win32_NetworkAdapter: name, AdapterType filtering
  - [ ] 802.11 standard inference from adapter name (ax=Wi-Fi 6, ac=Wi-Fi 5, n=Wi-Fi 4)
  - [ ] Driver version from Win32_PnPSignedDriver
- [ ] Implement `internal/capture/network/bluetooth.go`
  - [ ] Win32_PnPEntity: search for Bluetooth class device
- [ ] Implement `internal/capture/network/ethernet.go`
  - [ ] Win32_NetworkAdapter: AdapterType = "Ethernet 802.3", exclude virtual
- [ ] Implement `internal/capture/wwan/` (all files — see wwan-detection.md)
  - [ ] `pnp.go` — Win32_PnPEntity with pattern + vendor ID matching
  - [ ] `netadapter.go` — Win32_NetworkAdapter + Get-NetAdapter
  - [ ] `netsh.go` — netsh mbn show interfaces parser
  - [ ] `registry.go` — WwanSvc Enum count + NDIS registry check
  - [ ] `simslot.go` — SmartCardReader SIM slot detection
  - [ ] `mbapi.go` — Mobile Broadband API (optional, graceful fallback)
  - [ ] `vendors.go` — Known vendor ID map (Sierra/Fibocom/Qualcomm/etc.)
  - [ ] `confidence.go` — Confidence level calculation from multi-method results
  - [ ] `wwan.go` — Detect() entry point that runs all sub-detectors
  - [ ] Unit tests: all 10 test cases from wwan-detection.md
- [ ] Implement `internal/capture/features/features.go`
  - [ ] Fingerprint reader: Win32_PnPEntity name search ("fingerprint", "biometric")
  - [ ] Webcam: Win32_PnPEntity imaging device search
  - [ ] Keyboard backlight: root\WMI LENOVO_KEYBOARD_LIGHT (graceful fallback)
  - [ ] NFC: Win32_PnPEntity name search ("NFC", "Near Field")
  - [ ] Smart card reader: Win32_PnPEntity class search
- [ ] Implement `internal/capture/os/os.go`
  - [ ] Registry HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion
  - [ ] ProductName, DisplayVersion, CurrentBuild, UBR, InstallDate
  - [ ] shortName lookup table (Windows 10 Pro → Win10 Pro, etc.)
- [ ] Implement `internal/capture/capture.go` (orchestrator)
  - [ ] Run all sub-captures
  - [ ] Assemble MachineCapture struct
  - [ ] Return errors non-fatally where possible (partial capture better than no capture)
- [ ] Implement `internal/condition/prompt.go`
  - [ ] Display parts list interactively (lid/back/sides/keyboard/trackpad/screen)
  - [ ] Accept grade input per part (E=Excellent, VG=VeryGood, G=Good, F=Fair, FP=ForParts)
  - [ ] Accept optional free-text note
  - [ ] Confirm summary before saving
- [ ] Implement `internal/condition/condition.go`
  - [ ] Grade calculation (worst-part logic)
  - [ ] ForParts override
  - [ ] Grade score map
- [ ] Implement `internal/enrichment/catalog.go`
  - [ ] Load and parse config.json format
  - [ ] Resolve by systemSKUNumber (exact match first, then 4-char type prefix fallback)
  - [ ] Return ModelEntry or not-found indicator (no Environment.Exit)
- [ ] Implement `internal/enrichment/github.go`
  - [ ] Download raw file from GitHub using net/http
  - [ ] GITHUB_TOKEN support
- [ ] Implement `internal/enrichment/cache.go`
  - [ ] TTL-based local cache (~/.inventory/metadata.json)
  - [ ] Cache freshness check
- [ ] Implement `internal/enrichment/enrichment.go`
  - [ ] Orchestrate: cache check → download if stale → resolve → populate metadata.*
  - [ ] Print PSREF warning if model not found
  - [ ] Mirror wwanCapableChassisKnown into wwan section
- [ ] Wire `inventory capture` command end-to-end
- [ ] Write all unit tests (target >80% coverage on critical paths)
- [ ] Test on a real Windows machine with a ThinkPad (if available)

---

## Phase 4 — HTML Generation

- [ ] Implement `internal/html/templates/default.html` (port from legacy, embedded via go:embed)
  - [ ] Remove external Australia Post logo (or make optional)
  - [ ] Make shipping section use template tokens, not hardcoded strings
  - [ ] Preserve condition guide wording from legacy template
  - [ ] Preserve battery disclaimer wording
  - [ ] Preserve WWAN disclaimer wording (adapt for new 4-path WWAN section)
- [ ] Implement `internal/html/template.go` (token substitution engine)
  - [ ] Raw HTML path for subtitle (no escaping)
  - [ ] Escaped path for all user data
- [ ] Implement `internal/html/grading.go`
  - [ ] Display label lookup: "VeryGood" → "Very Good" (bug fix 2)
  - [ ] Grade color palette (use newer GradePalette values from GradePalette.cs)
  - [ ] Test: VeryGood maps to "Very Good" with space
- [ ] Implement `internal/html/headline.go` (HeadlineBuilder)
  - [ ] BuildTitle(): use busType display label for storage (NVMe SSD / SATA SSD / HDD) (bug fix 3)
  - [ ] BuildSubtitle(): use raw `&bull;` separator, do not escape (bug fix 1)
  - [ ] Test: NVMe → "NVMe SSD", SATA → "SATA SSD", HDD → "HDD", Unknown → "SSD"
  - [ ] Test: subtitle contains "&bull;" verbatim (not "&amp;bull;")
- [ ] Implement `internal/html/sections.go`
  - [ ] `BuildQuickHighlights()` — CPU, RAM, GPU(s), Storage, OS
  - [ ] `BuildSpecsThisUnit()` — detailed spec table
  - [ ] `BuildWifi()` — Wi-Fi generation + radios
  - [ ] `BuildDisplay()` — size, resolution, refresh, touch
  - [ ] `BuildBattery()` — capacity, health, cycle count + disclaimer
  - [ ] `BuildWWAN()` — 4-path WWAN section (A: confirmed, B: capable+absent, C: not detected, D: unknown/legacy)
  - [ ] `BuildPorts()` — enabled ports only
  - [ ] `BuildIncluded()` — included items list
  - [ ] `BuildNotes()` — notes list
  - [ ] `BuildCondition()` — grade badge + per-part table + note
  - [ ] All sections return empty string when data absent (no broken HTML)
- [ ] Implement `internal/html/html.go` (Generate entry point)
- [ ] Create HTML snapshot test fixtures
  - [ ] All 13 required snapshots (see architecture.md test strategy)
- [ ] Implement snapshot test runner
- [ ] Implement `inventory generate` command
- [ ] Implement `inventory validate` command
- [ ] Implement `inventory enrich` command
- [ ] Implement `inventory inspect` command

---

## Phase 5 — Migration + Cleanup

- [ ] Implement `internal/migration/iniparser.go`
  - [ ] Port IniFile.cs INI section parser to Go
  - [ ] Handle: `[Section]`, `Key=Value`, multi-line comments
- [ ] Implement `internal/migration/txtparser.go`
  - [ ] Port FullParser.cs (INI sections: CPU, RAM, GPU, Disk, WiFi, Windows)
  - [ ] Port CompactParser.cs (key: value one-liners)
  - [ ] Port NormalizedParser.cs (flat key: value for battery, display)
  - [ ] Preserve GpuExtractor.cs GPU multi-section logic
- [ ] Implement `internal/migration/migration.go`
  - [ ] Scan directory for TXT triplets
  - [ ] Parse each triplet → MachineCapture struct
  - [ ] Set `wwan.wwanConfidence = "unknown"`, appropriate note
  - [ ] Set `tool.capturedBy = "migrate-legacy"`
  - [ ] Continue on parse errors if --continue-on-error flag set
  - [ ] Report parse errors with filename + reason
- [ ] Implement `inventory migrate-legacy` command
- [ ] Implement `inventory sync-metadata` command
  - [ ] Download config.json from GitHub
  - [ ] Update local cache
  - [ ] Report cache path and next-refresh time
- [ ] Final validation checklist
  - [ ] Generate listings for all 15 known model codes in config.json
  - [ ] Compare output HTML to legacy-generated HTML (visual + structural comparison)
  - [ ] Verify busType labels correct (no "HDD" for SSDs)
  - [ ] Verify "Very Good" renders with space
  - [ ] Verify subtitle has no `&amp;bull;`
  - [ ] Verify WWAN section renders all 4 paths correctly
  - [ ] Verify PSREF warning format and content
  - [ ] Test migration of legacy TXT triplets → validate output JSON
- [ ] Deprecation notices
  - [ ] Add DEPRECATED.md to each legacy directory
  - [ ] Do NOT delete legacy code yet

---

## Known Risks

1. **WMI admin requirement**: Some WMI queries (Win32_WinSAT, root\WMI battery) require elevation. Plan for graceful partial capture if not elevated — capture what's possible, warn about missing data.

2. **WWAN detection reliability**: WWAN adapter may not appear in Win32_NetworkAdapter until SIM inserted or WWAN radio enabled. Always check Win32_PnPEntity as primary. BIOS-disabled WWAN is undetectable via software.

3. **Screen size from WMI**: WmiMonitorBasicDisplayParams.MaxHorizontalImageSize may return 0 or incorrect values on some machines (especially external monitors misreporting). Fall back to config metadata if available.

4. **Lenovo WMI namespace (root\WMI)**: LENOVO_KEYBOARD_LIGHT and other Lenovo-specific classes may not exist on all ThinkPad models or BIOS versions. Always wrap in try/catch equivalent (recovered error handling).

5. **config.json coverage**: Only 15 model entries currently. PSREF warning will fire for any new model. This is expected behavior, not a bug. The workflow is designed around this.

6. **PowerShell startup time**: Each PowerShell subprocess adds ~100ms. The full capture runs ~10-15 PowerShell queries. Total capture time estimate: 2-4 seconds. Acceptable for a once-per-machine workflow. Optimize by batching queries where possible (single PowerShell session, multiple WMI queries).

7. **Go WMI namespace access**: `MSFT_PhysicalDisk` (for busType) requires `root\Microsoft\Windows\Storage` namespace, which requires Windows 8+. For older Windows, fall back to `Win32_DiskDrive.InterfaceType` (less precise but widely available).

8. **`20VE` 4-character SKU edge case**: ThinkBook 15 G2 ITL has a 4-character model code (`20VE`) which is unusual. The catalog resolution must handle 4-character exact match as well as 10-character exact match and 4-character prefix match.

---

## Open Questions (Resolved in Phase 2)

| Question | Resolution |
|----------|------------|
| Go vs C# vs Rust? | **Go.** Single binary, no runtime, best cross-platform support. |
| PowerShell vs CGO vs wmic for WMI? | **PowerShell with ConvertTo-Json.** Most reliable, structured output, supports all required namespaces. |
| How to test WMI-dependent code? | **PowerShellRunner interface** with mock responses in tests. |
| WWAN runtime or metadata only? | **Both.** Runtime detection for modem, metadata for chassis capability. |
| config.json flat file or per-model files? | **Flat file (unchanged format).** Maintains legacy compatibility and simple GitHub sync. |
| Condition prompting: TUI or simple input? | **Simple line-based input.** Easy to implement, no dependency. Can upgrade to TUI later. |
| Australia Post logo: embed or remove? | **Remove the external URL.** The Wikimedia URL is fragile. Make shipping section text-only, logo optional via config. |
| Express Post price: $10 or $23? | **Configurable via `listing.shipping.expressPostFeeAUD`.** Default: $23 (matching run-html.zsh). $10 was a template bug. |
| Batch processing or single-machine? | **Single-machine per run** for capture. Batch processing supported for `generate` and `migrate-legacy`. |
| GitHub sync: native or git pull? | **Native HTTP.** Uses same approach as PcDumpTool's GitHubRepositoryClient. |

---

## Open Questions (Unresolved)

1. Should the metadata catalog support per-type (4-char) entries in addition to per-model (10-char) entries? Benefit: one entry covers all variants of a model family. Risk: less precision, may need override for variant-specific differences.

2. Should `inventory capture` prompt for shipping information, or should shipping be a global config file? Current design: shipping defaults applied at generate time. No prompt during capture.

3. Should there be a `--dry-run` flag for `migrate-legacy` that shows what would be produced without writing files?

---

**Out of scope (not planned):**
- macOS hardware capture
- Linux hardware capture
- Remote/networked workflows
- GUI frontend
- Plugin system or RPC layer
