# Test Failures and Regressions

Tracks every discovered test failure, its root cause, fix strategy, and prevention approach.

---

## Regression 001 — MockRunner prefix collision in QueryWMI

**Discovered:** Phase 3 — first `go test ./...` run  
**File:** `internal/capture/powershell/runner_mock.go`  
**Failing test:** `TestDetect_OEMPlaceholderNormalization` (in `internal/capture/machine/detect_test.go`)

### Symptom

The OEM placeholder normalization test registered two separate WMI class responses:

```go
runner.AddResponse("Win32_ComputerSystem", oemPlaceholderCSJSON)      // OEM garbage
runner.AddResponse("Win32_ComputerSystemProduct", cspFallbackJSON)    // valid fallback
```

The `Win32_ComputerSystemProduct` query returned the OEM placeholder response instead of
the fallback, so `info.SystemSKUNumber` stayed empty and `info.SKUSource` remained `unknown`.

### Root Cause

`MockRunner.QueryWMI` built a full PowerShell script via `BuildWMIScript` and then called
`Run(script)`, which uses `strings.Contains(script, pattern)` for matching.

The script generated for `Win32_ComputerSystemProduct` was:

```
Get-CimInstance -Namespace 'root\cimv2' -ClassName 'Win32_ComputerSystemProduct' ...
```

`strings.Contains(script, "Win32_ComputerSystem")` is **true** because
`"Win32_ComputerSystemProduct"` contains `"Win32_ComputerSystem"` as a prefix substring.
Responses are checked in insertion order, so the first match (OEM JSON) won.

### Fix

`MockRunner.QueryWMI` now performs exact WMI class-name matching against `r.pattern`
**before** falling back to script-level substring matching:

```go
for _, r := range m.responses {
    if r.pattern == class {   // exact match — no prefix collision
        m.Calls = append(m.Calls, class)
        return NormalizeWMIRows([]byte(r.response))
    }
}
// Only if no exact match: build full script and use substring matching via Run()
```

The same priority applies to error responses.

### Business Impact

The SKU fallback chain is the canonical source of Lenovo machine identifiers
(e.g. `20L9001MUS`). A broken fallback means:
- Wrong machine type extracted
- PSREF lookup fails or matches wrong model
- Metadata enrichment fails silently
- WWAN capability inference incorrect
- Listing accuracy degraded

### Prevention

- Never use plain `strings.Contains` for WMI class name matching — WMI class names
  are hierarchically named and prefix collisions are common (e.g. `Win32_Disk` vs
  `Win32_DiskDrive` vs `Win32_DiskPartition`).
- When adding new WMI queries, add a test that also queries a WMI class whose name
  is a prefix of the new class name, and assert both return independent responses.
- `WasCalled(pattern)` still uses substring matching on `m.Calls` — keep pattern
  strings specific enough to avoid false positives there too.

---

## Regression 002 — Legacy import WWAN notes missing command name

**Discovered:** Phase 3 — first `go test ./...` run  
**File:** `internal/migration/legacy.go`  
**Failing test:** `TestImportLegacyJSON_WWANAlwaysUnknown` (in `internal/migration/legacy_test.go`)

### Symptom

```
assert.Contains(t, root.WWAN.Notes, "migrate-legacy")
// FAIL: "Imported from legacy format. WWAN detection was not performed..."
//       does not contain "migrate-legacy"
```

### Root Cause

The initial `Notes` string described the situation but did not include the literal CLI
command name `migrate-legacy`, which the test (correctly) requires to appear in the
notes so operators know exactly what produced the file and how to act on it.

### Fix

Updated `Notes` to read:

```
"Imported via migrate-legacy from legacy format. WWAN detection was not performed
during original capture. Run 'inventory enrich' on an active Windows session to
detect WWAN hardware."
```

### Rationale for the Test's Requirement

Legacy-imported JSON files have lower data confidence than live captures. An operator
reading the notes field must be able to identify:

1. That WWAN was never detected (not `absent` — just never checked)
2. Which tool produced the file (`migrate-legacy`)
3. What action is needed (`inventory enrich`)

Embedding the command name in the notes string makes the file self-documenting.

### Prevention

- WWAN notes strings for any non-live-capture source MUST include:
  - The name of the command/path that produced the file
  - An explicit statement that detection was not run
  - The remediation command
- Add `assert.Contains(t, root.WWAN.Notes, <command-name>)` in every import/migration
  test that produces a `ListingRoot`.

---

## General Rules for This Project

1. **Exact WMI class names in `AddResponse`** — always use the exact class name as the
   pattern (e.g. `"Win32_ComputerSystemProduct"` not `"ComputerSystemProduct"`).
   `QueryWMI` will exact-match on it.

2. **Substring patterns in `AddResponse` for `Run()`** — only use substring patterns
   when calling `Run()` directly (non-WMI scripts). Keep patterns specific.

3. **WWAN notes must be self-documenting** — any code path that sets `WWANInfo.Notes`
   must include enough context for an operator to act without reading source code.

4. **SKU fallback chain is hardened** — do not simplify or remove fallback steps without
   adding replacement coverage for all documented OEM placeholder variants.
