# Operator Workflow

Complete guide for operators: machine receipt to published eBay listing.

---

## 1. Capture Workflow

### Prerequisites

- Windows machine (hardware capture is Windows-only)
- Administrator privileges recommended (some battery and WWAN queries require elevation)
- `inventory.exe` binary available on PATH or in the working directory

### Running the Capture

Open a PowerShell or CMD window as Administrator, navigate to your working directory, and run:

```bash
inventory capture
```

The tool will:
1. Check that you are running on Windows
2. Warn if not running as Administrator
3. Detect all hardware components (takes ~10–30 seconds)
4. Print a hardware summary
5. Prompt for condition grades

### Hardware Summary

After detection, you will see output like:

```
Detecting hardware...

Hardware detected:
  Machine:  ThinkPad T580 (20L9001MUS)
  Serial:   PF26X6RQ
  CPU:      Intel Core i7-8550U (4C/8T)
  RAM:      16 GB DDR4
  Storage:  512 GB NVMe SSD (Samsung MZNLN512HAJQ)
  GPU:      Intel UHD 620 (integrated)
  Display:  15.6" 1920x1080
  Battery:  89% health (142 cycles)
  WiFi:     Wi-Fi 5 (Intel Wireless-AC 8265)
  WWAN:     Sierra Wireless EM7455 [confirmed]

Warnings (1):
  [battery] root\WMI BatteryCycleCount not accessible (may require elevation)
```

Review the summary before continuing. If the machine model or serial look wrong, press Ctrl+C and investigate.

### Condition Prompting Walkthrough

After the hardware summary, you will be prompted for condition grades:

```
=== Machine Condition Assessment ===
Enter a grade for each part:
  E = Excellent  VG = Very Good  G = Good  F = Fair  FP = For Parts

  Lid (top cover)      [E/VG/G/F/FP]: vg
  Bottom cover         [E/VG/G/F/FP]: g
  Sides / edges        [E/VG/G/F/FP]: g
  Keyboard             [E/VG/G/F/FP]: e
  Trackpad             [E/VG/G/F/FP]: e
  Screen               [E/VG/G/F/FP]: e

Optional note (press Enter to skip):
Minor scuff on lid near hinge.
```

**Grade meanings:**

| Grade   | Meaning |
|---------|---------|
| E (Excellent) | No visible wear. Like new cosmetically. |
| VG (Very Good) | Minor cosmetic wear only. Fully functional. |
| G (Good) | Light wear consistent with normal use. All functions work. |
| F (Fair) | Noticeable wear, scuffs or marks. All functions work. |
| FP (For Parts) | Significant damage or non-functional. |

The overall grade is automatically set to the worst part grade.

### Output Location

The JSON file is saved as `{serial}.json` in the current directory:

```
PF26X6RQ.json
```

Override the output path with `--out`:

```bash
inventory capture --out /path/to/machines/PF26X6RQ.json
```

---

## 2. Enrichment Workflow

### What Enrichment Does

Enrichment fetches the machine catalog from GitHub and fills in:
- `metadata.modelGenericName` (human-readable model family name)
- `metadata.yearOfRelease`
- `metadata.ports` (port list from PSREF)
- `wwan.wwanCapableChassisKnown` (whether this model series supports WWAN)
- `metadata.wwanCapableChassisKnown`
- Dimensions and weight

Enrichment runs automatically during `inventory capture` unless `--no-enrich` or `--offline` is set.

### Running Enrichment Manually

```bash
inventory enrich PF26X6RQ.json
```

This updates the JSON file in-place.

### When You See the PSREF Warning

If the machine's SKU is not in the catalog:

```
WARNING:
No metadata found for machine type 20L9004MAU.

Please retrieve specifications from Lenovo PSREF and add a metadata entry.

Detected:
  Model:        ThinkPad T580
  Machine type: 20L9
  Serial:       SANITIZED-001
  Family:       ThinkPad
```

**What to do:**

1. Go to Lenovo PSREF: https://psref.lenovo.com
2. Search for the machine type (e.g., "ThinkPad T580")
3. Find the correct PDF for this model family
4. Note: WWAN capability, ports, dimensions, weight, release year
5. Add a catalog entry (see Section 5 below)
6. Re-run enrichment: `inventory enrich PF26X6RQ.json`

---

## 3. HTML Generation Workflow

### Generating HTML from Existing JSON

```bash
inventory generate PF26X6RQ.json
```

This writes `PF26X6RQ.html` alongside the JSON file.

Override the HTML output path:

```bash
inventory generate PF26X6RQ.json --out /path/to/listings/PF26X6RQ.html
```

### One-Step Workflow: Capture + HTML Together

Use `--html` during capture to generate HTML immediately after condition prompts:

```bash
inventory capture --html
```

This produces both `PF26X6RQ.json` and `PF26X6RQ.html` in a single command.

### Where the HTML is Saved

By default, HTML is saved in the same directory as the JSON, with `.html` extension:

```
PF26X6RQ.json   ← source of truth
PF26X6RQ.html   ← generated listing
```

Upload `PF26X6RQ.html` directly to eBay's listing editor (paste HTML mode).

---

## 4. PSREF Correction Workflow

When a machine's SKU is unknown or metadata is incomplete.

### Full Walkthrough

**Step 1 — Identify the machine type**

From the capture output or JSON file:
```json
"machine": {
  "systemSKUNumber": "20L9004MAU",
  "machineType": "20L9",
  "model": "ThinkPad T580"
}
```

**Step 2 — Look up on PSREF**

URL pattern:
```
https://psref.lenovo.com/syspool/Sys/PDF/ThinkPad/ThinkPad_T580/ThinkPad_T580_Spec.PDF
```

Or search: https://psref.lenovo.com

**Step 3 — Identify the WWAN capability**

In the PSREF PDF, look for:
- "Wireless WAN" row in the Communications table
- "Nano-SIM slot" in the I/O ports table
- Whether WWAN is listed as optional or standard

**Step 4 — Add a catalog entry**

See Section 5 for format. Add your entry to the catalog JSON file.

**Step 5 — Re-enrich the capture**

```bash
inventory enrich PF26X6RQ.json
```

**Step 6 — Re-generate HTML**

```bash
inventory generate PF26X6RQ.json
```

---

## 5. Metadata Contribution Workflow

The catalog is a JSON file hosted on GitHub at:
```
https://raw.githubusercontent.com/repasscloud/inventory/main/config.json
```

### Minimum Required Fields for a Useful Entry

```json
"20L9004MAU": {
  "manufacturer": "Lenovo",
  "modelGenericName": "T580 ThinkPad (type 20L9, 20LA)",
  "yearOfRelease": 2018
}
```

### Full Entry with WWAN and Ports

```json
"20L9004MAU": {
  "manufacturer": "Lenovo",
  "modelGenericName": "T580 ThinkPad (type 20L9, 20LA)",
  "yearOfRelease": 2018,
  "screenBrightnessNits": "220 / 250 / 300",
  "wwanCapable": true,
  "wwanCapableChassisKnown": true,
  "simSlotPotential": true,
  "touchscreenPotential": false,
  "dimensions": {
    "widthCm": 36.58,
    "depthCm": 25.28,
    "heightCm": 2.02
  },
  "weight": {
    "kg": 1.95,
    "lbs": 4.29,
    "notes": "Starting at 1.95 kg for integrated graphics model"
  },
  "ports": [
    { "enabled": true, "name": "USB-A (USB 3.1 Gen 1)", "count": 2 },
    { "enabled": true, "name": "Thunderbolt 3 (USB-C)", "count": 1 },
    { "enabled": true, "name": "HDMI 1.4b", "count": 1 },
    { "enabled": true, "name": "RJ45 Ethernet", "count": 1 },
    { "enabled": true, "name": "Nano-SIM slot", "count": 1, "notes": "WWAN models only" },
    { "enabled": true, "name": "4-in-1 card reader", "count": 1 }
  ]
}
```

### Key Fields Explained

| Field | Type | Notes |
|-------|------|-------|
| `manufacturer` | string | "Lenovo", "Dell", "HP" |
| `modelGenericName` | string | Human-readable name, e.g. "T580 ThinkPad (type 20L9, 20LA)" |
| `yearOfRelease` | int | Year the model was released |
| `wwanCapable` | bool | True if any SKU in this family supports WWAN |
| `wwanCapableChassisKnown` | bool | True if the chassis has WWAN antenna holes / SIM slot |
| `simSlotPotential` | bool | True if the chassis has a SIM card slot |
| `touchscreenPotential` | bool | True if touchscreen is available as an option |
| `ports[].name` | string | Exact PSREF wording where possible |
| `ports[].notes` | string | "WWAN models only", "Optional", etc. |

### How to Submit

**Option 1 — Direct edit (if you have access):**

Edit `config.json` in the repository and commit.

**Option 2 — Pull request:**

1. Fork the repository
2. Edit `config.json`
3. Submit a PR with the title: `catalog: add {modelGenericName}`

---

## 6. Quick Reference: Common Flag Combinations

```bash
# Full workflow in one command (capture + condition + enrich + HTML)
inventory capture --html

# Offline capture (no network), skip condition prompts
inventory capture --skip-condition --offline

# Capture and save to a specific path
inventory capture --out /machines/PF26X6RQ.json

# Generate HTML from existing JSON
inventory generate PF26X6RQ.json

# Validate before generating
inventory validate PF26X6RQ.json && inventory generate PF26X6RQ.json

# Force re-enrichment from fresh catalog
inventory enrich PF26X6RQ.json

# Enrich without writing to file (inspect mode)
inventory inspect

# Migrate legacy TXT files
inventory migrate-legacy --dir ./INST

# Refresh the local metadata cache from GitHub
inventory sync-metadata
```

---

## 7. Regenerating Listings from JSON

Use `inventory generate` when you have an existing `.json` file and want to produce
or update the HTML listing without recapturing hardware.

Common scenarios:
- You made edits to the JSON (corrected a spec, updated condition)
- You want to regenerate after updating the metadata catalog
- You are running on a MacBook and just need the HTML

### Usage

```bash
# Generate HTML from an existing JSON file
inventory generate machine.json

# Generate to a specific output path
inventory generate machine.json --out listing.html

# Validate the JSON before generating
inventory generate machine.json --validate-only

# Re-enrich from catalog, then generate
inventory generate machine.json --enrich

# Validate and enrich without writing HTML (debugging)
inventory generate machine.json --enrich --no-html
```

---

## 8. When to Use capture vs generate

| Situation | Command |
|-----------|---------|
| New machine, first capture | `inventory capture` |
| Re-generate HTML after JSON edit | `inventory generate` |
| Generate HTML on macOS | `inventory generate` |
| Update listing after catalog refresh | `inventory generate --enrich` |
| Check if JSON is valid | `inventory generate --validate-only` |
| Capture + HTML in one step | `inventory capture --html` |

**Key rule:** `capture` is Windows-only and writes authoritative hardware data.
`generate` is cross-platform and only reads + transforms existing data.
Never run `capture` again on the same machine just to update the HTML — edit the JSON and run `generate` instead.

---

## 9. Troubleshooting

### "capture requires Windows"

You are running `inventory capture` on macOS or Linux. Use a Windows machine.
For generating HTML from existing JSON, use `inventory generate` — it works on macOS.

### Serial is "unknown" or empty

The machine may have an unusual BIOS or non-standard WMI responses.
Check `Win32_BIOS.SerialNumber` manually with:

```powershell
Get-CimInstance Win32_BIOS | Select-Object SerialNumber
```

If empty, the machine likely has a cleaned BIOS. Set the serial manually by editing the JSON:
```json
"machine": {
  "serial": "MANUALLY-SET-001"
}
```

### Battery data is incomplete

Some machines require Administrator to access `root\WMI` battery classes.
Run `inventory capture` as Administrator.

### WWAN shows "unknown" instead of "absent"

Run `inventory enrich` to fetch catalog metadata. If the catalog says the model
doesn't support WWAN, the status will update to reflect that.

### HTML listing shows wrong title

The title is stored in `listing.title` in the JSON. Edit the JSON file and re-run
`inventory generate` to get the updated HTML.
