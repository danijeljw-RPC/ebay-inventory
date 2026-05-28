# Catalog System

## What is the catalog?

The catalog is a JSON file that stores PSREF-sourced hardware metadata for known Lenovo machine SKUs. It is the source of truth for information the hardware capture step cannot detect at runtime — display brightness, WWAN slot presence, port lists, physical dimensions, release year, and maximum RAM.

The catalog is separate from the captured JSON (`{serial}.json`). It is maintained centrally and applied to captured data during the **enrichment** stage.

---

## When is it used?

| Stage | Command | Catalog involved? |
|---|---|---|
| Hardware capture | `inventory capture` | Yes — enrichment runs automatically after capture |
| Standalone enrichment | `inventory enrich <file.json>` | Yes |
| HTML generation | `inventory generate-html` | Indirectly — reads enriched JSON |
| Validation | `inventory validate` | No |
| Metadata sync | `inventory sync-metadata` | Yes — downloads fresh catalog to local cache |

The capture command (`inventory capture`) runs enrichment automatically as step 10. After the condition prompt, it fetches the catalog (or uses the local cache), looks up the captured SKU, and merges metadata into the output JSON.

---

## How the catalog drives enrichment

### 1. Model lookup

After capture, the enrichment pipeline looks up the machine's `systemSKUNumber` (e.g. `21QTS0CM00`) in `catalog.models`. Two lookup strategies run in order:

1. **Exact SKU match** — looks up `catalog.models["21QTS0CM00"]`. Used when the exact region/config variant is in the catalog.
2. **Machine type fallback** — if the exact SKU is not found, takes the first 4 characters (`21QT`) and returns any catalog entry whose `machineType` matches. This handles the common case where only one regional variant is in the catalog but the machine has a different suffix.

### 2. What gets written to the output JSON

When a catalog entry is found, these fields are merged into `metadata` in the output JSON:

| Catalog field | Output field | Used in HTML? |
|---|---|---|
| `manufacturer` | `metadata.manufacturer` | Yes |
| `modelGenericName` | `metadata.modelGenericName` | Yes — title and header |
| `family` | `metadata.modelGenericName` (fallback) | Yes |
| `releasedYear` / `yearOfRelease` | `metadata.yearOfRelease` | Yes |
| `screenBrightnessNits` | `metadata.screenBrightnessNits` | Yes |
| `wwanCapable` | `metadata.wwanCapableChassisKnown` + `wwan.capableChassisKnown` | Yes |
| `simSlotPotential` | `metadata.simSlotPotential` | Yes |
| `touchscreenPotential` | `metadata.touchscreenPotential` | Yes |
| `dimensions` | `metadata.dimensions` | Yes |
| `weight` | `metadata.weight` | Yes |
| `legacyPorts` | `metadata.ports` | Yes — port list in listing |

### 3. WWAN conflict detection

If the catalog says `wwanCapable: true` but the hardware capture detected no modem and set `wwan.confidence = "absent"`, a `WWAN_CONFLICT` warning is emitted. This flags units where a WWAN-capable chassis shipped without a modem installed.

---

## What happens when a catalog entry is missing

If neither the exact SKU nor the machine type is found in the catalog, the following happens:

1. `metadata.modelFound` is set to `false` in the output JSON.
2. A `SKU_NOT_FOUND` warning is recorded in the enrichment result.
3. A PSREF warning is printed to stderr with the detected machine info and a PSREF URL hint:

```
WARNING: No metadata found for SKU "21QTS0CM00"

Machine detected as: ThinkPad P14s Gen 6 (type 21QT)

To add metadata, retrieve specifications from Lenovo PSREF:
  https://psref.lenovo.com/Search/Lenovo/ThinkPad_P14s_Gen_6

Then add an entry to the metadata catalog and run:
  inventory sync-metadata

Fields required:
  - wwanCapable (critical)
  - displaySizes
  - displayResolutions
  - ports (for listing generation)
  - maxRamGB, ramType
  - screenBrightnessNits
  - dimensions
  - weight
  - releasedYear
```

4. The output JSON is still written — capture succeeds. Only enrichment is incomplete.
5. HTML generation will still work but will produce a listing with reduced detail (no port table, no brightness, no dimensions).

---

## Catalog source: GitHub and local cache

### How fetching works

The catalog is fetched from a GitHub raw URL on first use, then cached locally. The pipeline follows this priority order on every enrichment run:

```
1. Is local cache fresh (< 24 hours old)?
       YES → use cache, skip network
       NO  → fetch from GitHub

2. GitHub fetch successful?
       YES → save to cache, use result
       NO  → is a stale cache available (any age)?
             YES → use stale cache + emit CATALOG_FETCH_FAILED warning
             NO  → emit NO_CATALOG warning, enrichment skipped
```

### Cache location

The cache is stored at:

```
Windows:  C:\Users\<username>\.inventory\metadata.json
macOS:    /Users/<username>/.inventory/metadata.json
```

Cache TTL is **24 hours** (`DefaultCacheTTL` in `internal/enrichment/cache.go`).
A stale warning appears if the cache is older than **7 days**, even if still within TTL.

### Warning codes

| Code | Meaning |
|---|---|
| `NO_CATALOG` | Both network fetch and local cache failed. Enrichment skipped entirely. |
| `CATALOG_FETCH_FAILED` | Network fetch failed but stale cache was used as fallback. |
| `METADATA_STALE` | Cache is older than 7 days. Run `inventory sync-metadata` to refresh. |
| `SKU_NOT_FOUND` | SKU not in catalog. PSREF contribution required. |
| `MACHINE_TYPE_PARTIAL` | Exact SKU not found; matched on 4-char machine type from a different regional variant. |
| `WWAN_CONFLICT` | Catalog says WWAN-capable but no modem detected at runtime. |

---

## Configuring the catalog source

### Default GitHub URL

Defined in `internal/enrichment/github.go`:

```go
const DefaultCatalogURL = "https://raw.githubusercontent.com/danijeljw-RPC/ebay-inventory/main/config.json"
```

This is used by `Enrich()` when no override is provided. To change it, update this constant.

### Per-call override

`enrichment.EnrichOptions.CatalogURL` overrides the default for a single enrichment call:

```go
enrichResult, err := enrichment.Enrich(root, enrichment.EnrichOptions{
    CatalogURL: "https://raw.githubusercontent.com/yourorg/yourrepo/main/catalog.json",
})
```

### Offline / local file only

Set `Offline: true` and point `CachePath` at a local catalog file:

```go
enrichResult, err := enrichment.Enrich(root, enrichment.EnrichOptions{
    Offline:   true,
    CachePath: "/path/to/local/catalog.json",
})
```

No network request will be made. If the file does not exist, `ErrOfflineMode` is returned.

### GitHub authentication

If `GITHUB_TOKEN` is set in the environment, it is used as a bearer token on the fetch request. This avoids GitHub's unauthenticated rate limit (60 req/hour) in CI or automated contexts.

---

## Adding a new catalog entry

1. Open the deployed `config.json` in the `repasscloud/inventory` GitHub repository.
2. Add a new key under `models` using the full MTM/SKU as the key (uppercase, e.g. `21QTS0CM00`).
3. Source all values from Lenovo PSREF. The PSREF URL hint is printed automatically when a missing machine is captured.
4. The minimum required fields are: `sku`, `machineType`, `manufacturer`, `family`, `wwanCapable`.
5. For listing generation, also populate: `legacyPorts`, `screenBrightnessNits`, `displaySizes`, `displayResolutions`, `dimensions`, `weight`, `releasedYear`.
6. Run `inventory sync-metadata` on any machine to pull the updated catalog into the local cache.

---

## Legacy format compatibility

The system also accepts the **legacy `config.json` format** — a flat map where top-level keys are SKUs and values are model objects, with no `schemaVersion` or `models` wrapper:

```json
{
  "20L9001MUS": {
    "manufacturer": "Lenovo",
    "modelGenericName": "T580 ThinkPad (type 20L9, 20LA)",
    "yearOfRelease": 2018,
    "wwanCapableChassisKnown": true
  }
}
```

The loader detects this format automatically (no `models` key present) and re-maps fields to the current schema. Legacy field aliases:

| Legacy field | Maps to |
|---|---|
| `yearOfRelease` | `releasedYear` |
| `wwanCapableChassisKnown` | `wwanCapable` |
| `modelGenericName` | `modelGenericName` (same) |

---

## Files quick-reference

| File | Purpose |
|---|---|
| `internal/enrichment/catalog.go` | `ModelMetadata` struct, `LoadFromFile()`, lookup functions |
| `internal/enrichment/enrichment.go` | `Enrich()` — main pipeline, warning codes |
| `internal/enrichment/github.go` | `FetchCatalog()`, `DefaultCatalogURL` |
| `internal/enrichment/cache.go` | `CacheFilePath()`, `IsCacheFresh()`, `SaveCache()`, `DefaultCacheTTL` |
| `internal/enrichment/psref_warning.go` | `FormatPSREFWarning()`, `PSREFRequiredFields` |
| `testdata/fixtures/catalog_test.json` | Test fixture used by enrichment tests |
| `docs/catalog.example.json` | Full example catalog ready to deploy |
| `docs/catalog.schema.json` | JSON Schema for validation |
