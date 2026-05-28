// Package enrichment implements metadata enrichment for inventory captures.
// It fetches the catalog from GitHub (or local cache) and merges model metadata
// into a ListingRoot. Missing SKUs trigger PSREF workflow warnings.
package enrichment

import (
	"errors"
	"fmt"
	"time"

	"github.com/repasscloud/inventory/internal/schema"
)

// ErrOfflineMode is returned when offline mode is set and no cache exists.
var ErrOfflineMode = errors.New("offline mode: no local cache available")

// ErrNoCatalog is returned when both network fetch and cache lookup fail.
var ErrNoCatalog = errors.New("no catalog available: network fetch failed and no cache found")

// EnrichOptions controls the enrichment behaviour.
type EnrichOptions struct {
	CatalogURL  string        // GitHub raw URL for the catalog JSON
	CachePath   string        // local cache file path (defaults to CacheFilePath())
	Offline     bool          // if true, only use local cache
	ForceFetch  bool          // if true, skip TTL check and always fetch from network
	CacheTTL    time.Duration // cache TTL (defaults to DefaultCacheTTL)
}

// EnrichResult holds the outcome of an enrichment operation.
type EnrichResult struct {
	ModelFound    bool
	ModelMetadata *ModelMetadata
	Warnings      []EnrichWarning
	SourceURL     string
	CacheUsed     bool
	FetchedAt     string
}

// EnrichWarning represents a specific warning generated during enrichment.
type EnrichWarning struct {
	Code    string // warning code constant (e.g. "SKU_NOT_FOUND")
	Message string
	Field   string // which field triggered the warning (if applicable)
}

// Warning code constants.
const (
	WarnSKUNotFound       = "SKU_NOT_FOUND"
	WarnMachineTypePartial = "MACHINE_TYPE_PARTIAL"
	WarnWWANConflict       = "WWAN_CONFLICT"
	WarnMetadataStale      = "METADATA_STALE"
	WarnCatalogFetchFailed = "CATALOG_FETCH_FAILED"
	WarnNoCatalog          = "NO_CATALOG"
)

// staleCatalogAge is how old a cache must be before it triggers a stale warning.
const staleCatalogAge = 7 * 24 * time.Hour

// Enrich merges catalog metadata into an existing ListingRoot.
// It uses a cache-first strategy: fresh cache → use it; stale/missing cache → fetch from network.
// Returns the enrichment result and any warnings.
func Enrich(root *schema.ListingRoot, opts EnrichOptions) (*EnrichResult, error) {
	if opts.CachePath == "" {
		opts.CachePath = CacheFilePath()
	}
	if opts.CatalogURL == "" {
		opts.CatalogURL = DefaultCatalogURL
	}
	if opts.CacheTTL == 0 {
		opts.CacheTTL = DefaultCacheTTL
	}

	result := &EnrichResult{}
	var catalogData []byte
	var fetchErr error

	// --- Catalog acquisition ---

	if opts.Offline {
		// Offline mode: only use local cache.
		data, loadErr := LoadCache(opts.CachePath)
		if loadErr != nil {
			return nil, ErrOfflineMode
		}
		catalogData = data
		result.CacheUsed = true
		// Warn if cache is older than the stale threshold regardless of TTL.
		if cacheAge(opts.CachePath) > staleCatalogAge {
			result.Warnings = append(result.Warnings, EnrichWarning{
				Code:    WarnMetadataStale,
				Message: "running in offline mode with stale cache (older than 7 days)",
			})
		}
	} else if !opts.ForceFetch && IsCacheFresh(opts.CachePath, opts.CacheTTL) {
		// Cache is fresh — use it.
		data, err := LoadCache(opts.CachePath)
		if err == nil {
			catalogData = data
			result.CacheUsed = true
			// Warn if cache is between 7 days and TTL (stale signal even if still fresh).
			if cacheAge(opts.CachePath) > staleCatalogAge {
				result.Warnings = append(result.Warnings, EnrichWarning{
					Code:    WarnMetadataStale,
					Message: fmt.Sprintf("catalog cache is more than 7 days old; run 'inventory sync-metadata' to refresh"),
				})
			}
		}
	}

	// If we don't have catalog data yet, fetch from network.
	if catalogData == nil {
		data, err := FetchCatalog(opts.CatalogURL)
		if err != nil {
			fetchErr = err
			// Try stale cache as fallback.
			data, cacheErr := LoadCache(opts.CachePath)
			if cacheErr == nil && len(data) > 0 {
				catalogData = data
				result.CacheUsed = true
				result.Warnings = append(result.Warnings, EnrichWarning{
					Code:    WarnCatalogFetchFailed,
					Message: fmt.Sprintf("network fetch failed (%v); using stale cache", fetchErr),
				})
			} else {
				result.Warnings = append(result.Warnings, EnrichWarning{
					Code:    WarnNoCatalog,
					Message: fmt.Sprintf("no catalog available: %v", fetchErr),
				})
				return result, nil
			}
		} else {
			catalogData = data
			result.SourceURL = opts.CatalogURL
			result.FetchedAt = time.Now().UTC().Format(time.RFC3339)
			// Save to cache.
			_ = SaveCache(opts.CachePath, data)
		}
	}

	// --- Parse catalog ---
	catalog, err := LoadFromFile(catalogData)
	if err != nil {
		return result, fmt.Errorf("parse catalog: %w", err)
	}

	// --- Lookup model ---
	sku := root.Machine.SystemSKUNumber
	if sku == "" {
		result.Warnings = append(result.Warnings, EnrichWarning{
			Code:    WarnSKUNotFound,
			Message: "machine systemSKUNumber is empty — cannot perform enrichment",
			Field:   "machine.systemSKUNumber",
		})
		return result, nil
	}

	meta, found := catalog.LookupBySKU(sku)
	if !found {
		// Try 4-char machine type match.
		mt := root.Machine.MachineType
		if mt == "" && len(sku) >= 4 {
			mt = sku[:4]
		}
		if mt != "" {
			partialMatches, partialFound := catalog.LookupByMachineType(mt)
			if partialFound {
				// Use the first partial match as a best-effort enrichment.
				meta = partialMatches[0]
				result.Warnings = append(result.Warnings, EnrichWarning{
					Code:    WarnMachineTypePartial,
					Message: fmt.Sprintf("exact SKU %q not found; using machine-type %q match from %q", sku, mt, meta.SKU),
					Field:   "machine.systemSKUNumber",
				})
			}
		}

		if meta == nil {
			// Not found at all.
			result.ModelFound = false
			result.Warnings = append(result.Warnings, EnrichWarning{
				Code:    WarnSKUNotFound,
				Message: fmt.Sprintf("no metadata found for SKU %q — PSREF lookup required", sku),
				Field:   "machine.systemSKUNumber",
			})
			applyNoMetadata(root)
			return result, nil
		}
	}

	result.ModelFound = true
	result.ModelMetadata = meta

	// --- Apply metadata to root ---
	applyMetadata(root, meta, opts.CatalogURL, result.CacheUsed)

	// --- WWAN conflict check ---
	if meta.WWANCapable || meta.WWANCapableChassisKnown {
		if !root.WWAN.ModemDetected &&
			root.WWAN.Confidence == schema.WWANAbsent {
			result.Warnings = append(result.Warnings, EnrichWarning{
				Code:    WarnWWANConflict,
				Message: fmt.Sprintf("catalog says SKU %q is WWAN-capable but no modem was detected at runtime; unit may have shipped without modem", sku),
				Field:   "wwan.wwanModemDetected",
			})
		}
	}

	return result, nil
}

// applyMetadata merges ModelMetadata fields into the ListingRoot.Metadata section.
func applyMetadata(root *schema.ListingRoot, meta *ModelMetadata, sourceURL string, cacheUsed bool) {
	now := time.Now().UTC().Format(time.RFC3339)

	source := schema.MetadataSourceGitHub
	if cacheUsed {
		source = schema.MetadataSourceLocalCache
	}

	root.Metadata.EnrichedAt = now
	root.Metadata.EnrichedBy = fmt.Sprintf("%s/%s", schema.ToolName, schema.ToolVersion)
	root.Metadata.Source = source
	if sourceURL != "" {
		root.Metadata.SourceURL = sourceURL
	}
	root.Metadata.ModelFound = true

	if meta.Manufacturer != "" {
		root.Metadata.Manufacturer = meta.Manufacturer
	}
	if meta.ModelGenericName != "" {
		root.Metadata.ModelGenericName = meta.ModelGenericName
	}
	if meta.Family != "" && root.Metadata.ModelGenericName == "" {
		root.Metadata.ModelGenericName = meta.Family
	}
	if meta.ReleasedYear > 0 {
		root.Metadata.YearOfRelease = meta.ReleasedYear
	} else if meta.YearOfRelease > 0 {
		root.Metadata.YearOfRelease = meta.YearOfRelease
	}
	if meta.ScreenBrightnessNits != "" {
		root.Metadata.ScreenBrightnessNits = meta.ScreenBrightnessNits
	}

	// WWAN capability from catalog.
	wwanCapable := meta.WWANCapable || meta.WWANCapableChassisKnown
	root.Metadata.WWANCapableChassisKnown = &wwanCapable
	root.Metadata.SimSlotPotential = meta.SimSlotPotential
	root.Metadata.TouchscreenPotential = meta.TouchscreenPotential

	// Mirror WWAN capability to WWAN section.
	root.WWAN.CapableChassisKnown = &wwanCapable

	// Dimensions.
	if meta.Dimensions != nil {
		root.Metadata.Dimensions = &schema.Dimensions{
			WidthCm:  meta.Dimensions.WidthCm,
			DepthCm:  meta.Dimensions.DepthCm,
			HeightCm: meta.Dimensions.HeightCm,
			WidthIn:  meta.Dimensions.WidthIn,
			DepthIn:  meta.Dimensions.DepthIn,
			HeightIn: meta.Dimensions.HeightIn,
		}
	}

	// Weight.
	if meta.Weight != nil {
		root.Metadata.Weight = &schema.Weight{
			Kg:    meta.Weight.Kg,
			Lbs:   meta.Weight.Lbs,
			Notes: meta.Weight.Notes,
		}
	}

	// Ports — convert legacy format to schema.PortOption.
	if len(meta.LegacyPorts) > 0 {
		ports := make([]schema.PortOption, 0, len(meta.LegacyPorts))
		for _, p := range meta.LegacyPorts {
			ports = append(ports, schema.PortOption{
				Enabled: p.Enabled,
				Name:    p.Name,
				Count:   p.Count,
				Notes:   p.Notes,
			})
		}
		root.Metadata.Ports = ports
	}
}

// applyNoMetadata sets ModelFound = false and populates enrichment provenance.
func applyNoMetadata(root *schema.ListingRoot) {
	root.Metadata.ModelFound = false
	root.Metadata.EnrichedAt = time.Now().UTC().Format(time.RFC3339)
	root.Metadata.EnrichedBy = fmt.Sprintf("%s/%s", schema.ToolName, schema.ToolVersion)
}

// cacheAge returns the age of the cache file. Returns a very large duration if not found.
func cacheAge(path string) time.Duration {
	info, err := statFile(path)
	if err != nil {
		return 365 * 24 * time.Hour
	}
	return time.Since(info.ModTime())
}
