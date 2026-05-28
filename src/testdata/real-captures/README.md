# Real-World Capture Fixtures

This directory contains sanitized real-machine JSON capture files.
They are used for regression testing, HTML snapshot validation, and
as reference examples for the expected output format.

---

## What Goes Here

Sanitized JSON files captured from real machines using `inventory capture`.

These files:
- Have had identifying information replaced (see sanitization rules below)
- Are representative of real hardware configurations
- Cover diverse machine models and conditions

Do NOT commit:
- Files with real serial numbers
- Files with real hostnames or usernames
- Files with WWAN device IDs that could identify a unit

---

## Sanitization Rules

Before adding a file, replace identifying data:

| Field                        | Replace with                  |
|------------------------------|-------------------------------|
| `machine.serial`             | `SANITIZED-001`, `SANITIZED-002`, etc. |
| `machine.hostname`           | `WORKSTATION-001`, `WORKSTATION-002`, etc. |
| `tool.capturedBy`            | `sanitized-operator`          |
| `wwan.wwanDevices[].deviceId` | Remove last segment (keep vendor/product IDs) |
| `hardware.wifi.macAddress`   | Remove entirely               |
| `hardware.ram.modules[].serialNumber` | Remove entirely   |

Keep intact:
- `machine.systemSKUNumber` (needed for catalog lookup)
- `machine.model`, `machine.manufacturer`
- All hardware specs (CPU, RAM, storage sizes, etc.)
- `wwan.wwanDevices[].vendorId`, `productId` (not identifying)

---

## How to Add a New Capture

1. Capture the machine:
   ```bash
   inventory capture --out machine_raw.json
   ```

2. Open `machine_raw.json` and apply the sanitization rules above.

3. Rename the file:
   ```
   {machineType}_{condition}.json
   ```
   Examples:
   - `20L9_verygood.json` — ThinkPad T580, VeryGood condition
   - `20QN_good.json` — ThinkPad X390 Yoga, Good condition

4. Move to this directory.

5. Run the integration tests to confirm the file is valid:
   ```bash
   go test ./... -run TestIntegration
   ```

---

## Filename Convention

```
{4-char-machineType}_{condition}.json
```

| Condition  | Filename suffix |
|-----------|----------------|
| Excellent  | `_excellent`   |
| Very Good  | `_verygood`    |
| Good       | `_good`        |
| Fair       | `_fair`        |
| For Parts  | `_forparts`    |

If a machine has a notable feature, append it:
```
20L9_verygood_wwan.json
20QN_good_touch.json
```

---

## Files in This Directory

| File | Model | Condition | Notes |
|------|-------|-----------|-------|
| `20L9_verygood.json` | ThinkPad T580 (20L9) | Very Good | WWAN confirmed, 16GB, NVMe |
| `20QN_good.json` | ThinkPad X390 Yoga (20QN) | Good | No WWAN, touchscreen |
