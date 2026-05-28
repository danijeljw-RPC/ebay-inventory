# inventory

A tool for capturing Windows machine hardware, generating eBay listings, and managing Lenovo PSREF metadata.

---

## What it does

1. **Capture** — runs on a Windows machine, collects all hardware via WMI, prompts for condition, writes a `.json` file
2. **Generate** — reads that `.json` file and produces an eBay-ready `.html` listing
3. **Enrich** — fills in PSREF metadata (screen brightness, ports, WWAN capability) from a local catalog

Hardware capture is **Windows-only**.  
HTML generation and enrichment run on **Windows and macOS**.

---

## Requirements

- Go 1.24 or later
- Windows 10/11 for `capture` (Administrator recommended)
- macOS or Windows for `generate`, `enrich`, `validate`

---

## Running tests

```powershell
cd src
go test ./...
```

Expected output — packages with tests show `ok`, packages without test files show `?` (that is normal):

```
?   github.com/repasscloud/inventory/cmd/inventory        [no test files]
ok  github.com/repasscloud/inventory/internal/capture
ok  github.com/repasscloud/inventory/internal/capture/battery
ok  github.com/repasscloud/inventory/internal/capture/bluetooth
ok  github.com/repasscloud/inventory/internal/capture/cpu
ok  github.com/repasscloud/inventory/internal/capture/display
ok  github.com/repasscloud/inventory/internal/capture/ethernet
ok  github.com/repasscloud/inventory/internal/capture/features
ok  github.com/repasscloud/inventory/internal/capture/gpu
ok  github.com/repasscloud/inventory/internal/capture/machine
ok  github.com/repasscloud/inventory/internal/capture/powershell
ok  github.com/repasscloud/inventory/internal/capture/ram
ok  github.com/repasscloud/inventory/internal/capture/storage
ok  github.com/repasscloud/inventory/internal/capture/wifi
ok  github.com/repasscloud/inventory/internal/capture/wwan
ok  github.com/repasscloud/inventory/internal/condition
ok  github.com/repasscloud/inventory/internal/enrichment
ok  github.com/repasscloud/inventory/internal/html
?   github.com/repasscloud/inventory/internal/logging      [no test files]
ok  github.com/repasscloud/inventory/internal/migration
?   github.com/repasscloud/inventory/internal/platform     [no test files]
ok  github.com/repasscloud/inventory/internal/schema
ok  github.com/repasscloud/inventory/tests
```

If any `ok` line shows `FAIL` instead, run that package in isolation for detail:

```powershell
go test -v ./internal/capture/wwan/...
```

---

## Building

### Windows

```powershell
cd src
go build -o inventory.exe ./cmd/inventory/
```

Output: `src\inventory.exe`

Move it somewhere on your `PATH` or run it from the `src` directory:

```powershell
.\inventory.exe --help
```

### macOS

```bash
cd src
go build -o inventory ./cmd/inventory/
```

Output: `src/inventory`

```bash
./inventory --help
```

> **Note:** the macOS binary does not support `capture`. Running `inventory capture` on macOS exits immediately with a clear error.

---

## Windows — Capture mode

Run this on the machine you are listing. Administrator is recommended (some battery and WMI queries require elevation).

### Basic capture

```powershell
.\inventory.exe capture
```

This will:
1. Detect all hardware automatically
2. Print a hardware summary
3. Prompt you for condition grades (lid, keyboard, screen, etc.)
4. Save `{SERIAL}.json` in the current directory
5. Print the path to the output file

### Capture and generate HTML in one step

```powershell
.\inventory.exe capture --html
```

Produces both `{SERIAL}.json` and `{SERIAL}.html` in the current directory.

### Save to a specific file

```powershell
.\inventory.exe capture --out C:\Listings\PF26X6RQ.json
```

### Skip condition prompts

```powershell
.\inventory.exe capture --skip-condition
```

All condition fields default to `Good`. Edit the JSON afterwards if needed.

### Capture without network (no metadata enrichment)

```powershell
.\inventory.exe capture --offline
```

Use this if the machine has no internet access. WWAN capability and PSREF metadata will not be filled in. Run `inventory enrich` later from a machine with internet.

### All flags

| Flag | Default | Description |
|------|---------|-------------|
| `--out <path>` | `{SERIAL}.json` in current dir | Override output file path |
| `--html` | off | Also generate HTML after capture |
| `--offline` | off | Skip metadata enrichment |
| `--skip-condition` | off | Skip condition prompts |
| `--verbose` | off | Extra logging output |

### Where output goes

By default, the JSON file is written to the **current directory** with the machine serial number as the filename:

```
PF26X6RQ.json
```

To write to a specific folder:

```powershell
cd C:\Listings
.\inventory.exe capture
```

or use `--out`:

```powershell
.\inventory.exe capture --out C:\Listings\PF26X6RQ.json
```

---

## macOS — Generate mode only

macOS cannot capture hardware. Use it to generate HTML from JSON files captured on Windows.

### Generate HTML from a JSON file

```bash
./inventory generate PF26X6RQ.json
```

Output: `PF26X6RQ.html` in the same directory as the input file.

### Specify output path

```bash
./inventory generate PF26X6RQ.json --out ~/Desktop/listing.html
```

### Read from stdin, write to stdout

```bash
./inventory generate < PF26X6RQ.json > listing.html
```

### Re-enrich from catalog before generating

```bash
./inventory generate PF26X6RQ.json --enrich
```

This re-fetches the metadata catalog (or uses cache) and fills in any missing PSREF fields before generating HTML.

### Validate JSON without generating HTML

```bash
./inventory generate PF26X6RQ.json --validate-only
```

Prints validation results and exits. No HTML is written.

### All flags

| Flag | Default | Description |
|------|---------|-------------|
| `--out <path>` | `{input}.html` | Override output HTML path |
| `--enrich` | off | Run metadata enrichment first |
| `--validate-only` | off | Validate only, no HTML output |
| `--no-html` | off | Validate/enrich but do not write HTML |
| `--verbose` | off | Extra logging |
| `--template <path>` | embedded | Use a custom HTML template file |

---

## Reference / metadata catalog

### What it is

The metadata catalog is a JSON file containing PSREF-sourced specifications for known Lenovo models — ports, screen brightness, WWAN capability, weight, and more. It supplements the hardware detected at capture time.

### Where it lives at runtime

The catalog is cached locally at:

- **Windows:** `%USERPROFILE%\.inventory\catalog.json`
- **macOS:** `~/.inventory/catalog.json`

The tool downloads it from GitHub the first time and refreshes it when the cache is older than 7 days.

### How it is used

- During `capture`: automatically enriched after hardware detection (unless `--offline`)
- During `generate --enrich`: fetched/cached, then merged into the JSON in memory before HTML is written
- During `enrich`: explicitly updates the JSON file in place

### Syncing the catalog manually

```powershell
.\inventory.exe sync-metadata
```

Forces a fresh download regardless of cache age.

### Offline mode

If `--offline` is passed, the tool uses the existing cache file only. If no cache exists and `--offline` is set, enrichment is skipped and a warning is printed:

```
WARN: No local catalog cache found. Run 'inventory sync-metadata' when online.
```

### What happens if a machine is not in the catalog

You will see a warning like this:

```
WARNING: No metadata found for SKU "20L9001MUS"

Machine detected as: ThinkPad T580 (type 20L9)
Retrieve specifications from Lenovo PSREF:
  https://psref.lenovo.com/Search/Lenovo/ThinkPad_T580

Then add an entry to the metadata catalog and run:
  inventory sync-metadata
```

The tool continues. The JSON and HTML are still generated — PSREF fields will just be empty.

---

## Enriching an existing JSON file

After capturing, you can add or refresh metadata without recapturing:

```powershell
.\inventory.exe enrich PF26X6RQ.json
```

This fetches the catalog from GitHub (or local cache), looks up the machine SKU, and updates the `metadata` section of the JSON in place.

To write to a different file instead of overwriting the input:

```powershell
.\inventory.exe enrich PF26X6RQ.json --out PF26X6RQ-enriched.json
```

To use a local catalog file instead of fetching from GitHub:

```powershell
.\inventory.exe enrich PF26X6RQ.json --catalog .\catalog.json
```

### Catalog configuration

| Source | Details |
|--------|---------|
| Default remote URL | `https://raw.githubusercontent.com/danijeljw-RPC/ebay-inventory/main/catalog.json` |
| Local cache (auto) | Windows: `%USERPROFILE%\.inventory\catalog.json` / macOS: `~/.inventory/catalog.json` |
| `--catalog <path>` | Use a specific local catalog file (skips network fetch) |
| `GITHUB_TOKEN` env var | Set to avoid GitHub rate-limiting on catalog fetch |

### If the SKU is not in the catalog

```
WARNING: No catalog metadata found for SKU "21QTS0CM00".
Catalog source: https://raw.githubusercontent.com/danijeljw-RPC/ebay-inventory/main/catalog.json

Add an entry to the catalog and re-run:
  inventory enrich PF62FA4J.json
```

The JSON file is **not modified** when no metadata is found. Add the entry to the catalog, then re-run `enrich`.

---

## Validating a JSON file

```powershell
.\inventory.exe validate PF26X6RQ.json
```

Prints any schema errors and exits non-zero if the file is invalid.

---

## Logging

Logs are written to **stderr**. The HTML and JSON output are always written to files (or stdout when reading from stdin).

By default, only warnings and errors are logged. Use `--verbose` for full output:

```powershell
.\inventory.exe capture --verbose
.\inventory.exe generate file.json --verbose
```

Logs are **not persisted** to a file by default. To save them:

```powershell
.\inventory.exe capture --verbose 2> capture-log.txt
```

---

## End-to-end workflows

### Windows: capture and generate in one step

```powershell
cd C:\Listings
.\inventory.exe capture --html
```

Result:
```
C:\Listings\PF26X6RQ.json
C:\Listings\PF26X6RQ.html
```

Upload `PF26X6RQ.html` to eBay.

---

### Windows: capture first, generate later

```powershell
# Step 1 — capture hardware
.\inventory.exe capture --out C:\Listings\PF26X6RQ.json

# Step 2 — review and edit the JSON if needed (condition, notes, etc.)

# Step 3 — generate HTML
.\inventory.exe generate C:\Listings\PF26X6RQ.json
```

---

### macOS: generate HTML from a JSON captured on Windows

```bash
# Copy PF26X6RQ.json to your Mac, then:
./inventory generate PF26X6RQ.json
# Output: PF26X6RQ.html in the same folder
```

---

### Refreshing a listing after catalog update

```powershell
# Re-enrich and regenerate
.\inventory.exe enrich PF26X6RQ.json
.\inventory.exe generate PF26X6RQ.json
```

Or in one step:

```powershell
.\inventory.exe generate PF26X6RQ.json --enrich
```

---

## Troubleshooting

### Schema validation errors

```
WARN: [machine.systemSKUNumber] required field is empty
```

This means the JSON is missing a required field. Open the JSON file and check the `machine` section. Run `inventory inspect PF26X6RQ.json` to see a readable summary.

If you see many validation warnings on a file created with `migrate-legacy`, that is expected — legacy imports are incomplete by design.

---

### Missing SKU / PSREF warning

```
WARNING: No metadata found for SKU "20XX001MUS"
```

This machine is not in the local catalog yet. To add it:

1. Look up the model at [psref.lenovo.com](https://psref.lenovo.com)
2. Add an entry to the catalog JSON file
3. Run `inventory sync-metadata`
4. Re-run `inventory enrich PF26X6RQ.json`

The listing will still generate without the metadata — it just won't include ports, screen brightness, or WWAN capability information.

---

### WWAN status shows "Unknown"

```json
"wwan": {
  "wwanConfidence": "unknown"
}
```

This means WWAN detection was not run during capture (common with `migrate-legacy` imports or `--offline` captures on machines without WWAN drivers installed).

To detect WWAN on the machine:

```powershell
.\inventory.exe capture
```

Or, if you already have the JSON and want to re-run detection, recapture on the physical machine.

If the machine is known to support WWAN from PSREF, run enrichment to set `wwanCapableChassisKnown`:

```powershell
.\inventory.exe enrich PF26X6RQ.json
```

---

### Enrichment fails (network error)

```
WARN: catalog fetch failed — using stale cache (age: 12 days)
```

The tool will use the cached catalog. To force a fresh sync when online:

```powershell
.\inventory.exe sync-metadata
```

If there is no cache at all and enrichment fails, run with `--offline` to skip enrichment entirely:

```powershell
.\inventory.exe capture --offline
```

---

### "capture requires Windows" error on macOS

```
Error: capture requires Windows; use 'inventory generate' on other platforms
```

This is expected. You cannot capture hardware on macOS. Copy the `.json` file from the Windows machine and use `inventory generate` instead.

---

### Build errors

If `go build` fails with module errors:

```powershell
cd src
go mod tidy
go build ./cmd/inventory/
```

If `go` is not found, install Go 1.24+ from [go.dev/dl](https://go.dev/dl) and ensure it is on your `PATH`.
