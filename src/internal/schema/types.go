// Package schema defines all Go struct types corresponding to the inventory JSON schema.
// All structs use json tags with omitempty for optional fields.
// The schema is versioned: CurrentSchemaVersion = 1.
package schema

// CurrentSchemaVersion is the current schema version. Increment for breaking changes.
const CurrentSchemaVersion = 1

// ToolName is the canonical name of this tool.
const ToolName = "inventory"

// ToolVersion is the current version of this tool binary.
// Declared as var so the release workflow can override it via -ldflags.
var ToolVersion = "0.1.0"

// ---------------------------------------------------------------------------
// Enums
// ---------------------------------------------------------------------------

// SKUSource records which WMI field was used to resolve the SystemSKUNumber.
type SKUSource string

const (
	SKUSourceComputerSystem        SKUSource = "Win32_ComputerSystem.SystemSKUNumber"
	SKUSourceComputerSystemProduct SKUSource = "Win32_ComputerSystemProduct.IdentifyingNumber"
	SKUSourceComputerSystemVersion SKUSource = "Win32_ComputerSystemProduct.Version"
	SKUSourceBaseBoard             SKUSource = "Win32_BaseBoard.Product"
	SKUSourceLegacyTXTParse        SKUSource = "legacy-txt-parse"
	SKUSourceUnknown               SKUSource = "unknown"
)

// BusType describes the storage bus interface type.
// Fixes the legacy bug where "HDD" was always emitted regardless of actual type.
type BusType string

const (
	BusTypeNVMe    BusType = "NVMe"
	BusTypeSATA    BusType = "SATA"
	BusTypeHDD     BusType = "HDD"
	BusTypeUSB     BusType = "USB"
	BusTypeUnknown BusType = "Unknown"
)

// ConditionGrade is the operator-assigned cosmetic/functional grade for a part or overall machine.
// Stored as camelCase in JSON ("VeryGood"). The HTML renderer maps to display strings ("Very Good").
type ConditionGrade string

const (
	ConditionGradeExcellent ConditionGrade = "Excellent"
	ConditionGradeVeryGood  ConditionGrade = "VeryGood"
	ConditionGradeGood      ConditionGrade = "Good"
	ConditionGradeFair      ConditionGrade = "Fair"
	ConditionGradeForParts  ConditionGrade = "ForParts"
)

// ConditionGradeScore returns a numeric score for a grade, used in worst-part calculation.
// Lower score = worse condition.
func ConditionGradeScore(g ConditionGrade) int {
	switch g {
	case ConditionGradeExcellent:
		return 5
	case ConditionGradeVeryGood:
		return 4
	case ConditionGradeGood:
		return 3
	case ConditionGradeFair:
		return 2
	case ConditionGradeForParts:
		return 1
	default:
		return 0
	}
}

// WWANConfidence represents the confidence level for WWAN modem detection.
type WWANConfidence string

const (
	// WWANConfirmed: modem found and confirmed via >= 2 independent methods.
	WWANConfirmed WWANConfidence = "confirmed"
	// WWANLikely: modem found by one method or vendor ID matches but no active adapter.
	WWANLikely WWANConfidence = "likely"
	// WWANPossible: WWAN-suggesting name found but device is disabled or ambiguous.
	WWANPossible WWANConfidence = "possible"
	// WWANUnknown: no determination possible (legacy import or all methods returned ambiguous results).
	WWANUnknown WWANConfidence = "unknown"
	// WWANAbsent: all detection methods ran, nothing found.
	WWANAbsent WWANConfidence = "absent"
)

// DeviceBusType describes the PnP bus type of a WWAN device.
type DeviceBusType string

const (
	DeviceBusTypePCI     DeviceBusType = "PCI"
	DeviceBusTypeUSB     DeviceBusType = "USB"
	DeviceBusTypeSDIO    DeviceBusType = "SDIO"
	DeviceBusTypeUnknown DeviceBusType = "Unknown"
)

// MetadataSource records where the metadata enrichment data came from.
type MetadataSource string

const (
	MetadataSourceGitHub     MetadataSource = "github"
	MetadataSourceLocalCache MetadataSource = "local-cache"
	MetadataSourceNone       MetadataSource = "none"
)

// ---------------------------------------------------------------------------
// Top-Level Envelope
// ---------------------------------------------------------------------------

// ListingRoot is the top-level JSON document produced by inventory capture.
// This is the primary artifact — HTML is always generated from this.
type ListingRoot struct {
	SchemaVersion int         `json:"schemaVersion"`
	CapturedAt    string      `json:"capturedAt"`
	Tool          ToolInfo    `json:"tool"`
	Machine       MachineInfo `json:"machine"`
	Hardware      Hardware    `json:"hardware"`
	OS            OSInfo      `json:"os"`
	WWAN          WWANInfo    `json:"wwan"`
	Condition     Condition   `json:"condition"`
	Metadata      Metadata    `json:"metadata,omitempty"`
	Listing       Listing     `json:"listing,omitempty"`
}

// ToolInfo records provenance information about the capture tool run.
type ToolInfo struct {
	Name        string `json:"name"`
	Version     string `json:"version"`
	Platform    string `json:"platform"`
	CapturedBy  string `json:"capturedBy,omitempty"`
}

// ---------------------------------------------------------------------------
// Machine Identity
// ---------------------------------------------------------------------------

// MachineInfo holds the machine identity fields.
type MachineInfo struct {
	Manufacturer    string    `json:"manufacturer"`
	Model           string    `json:"model"`
	SystemSKUNumber string    `json:"systemSKUNumber"`
	MachineType     string    `json:"machineType,omitempty"`
	Serial          string    `json:"serial"`
	Family          string    `json:"family,omitempty"`
	Hostname        string    `json:"hostname,omitempty"`
	SKUSource       SKUSource `json:"skuSource"`
}

// ---------------------------------------------------------------------------
// Hardware
// ---------------------------------------------------------------------------

// Hardware holds all detected hardware subsections.
type Hardware struct {
	CPU        CPUInfo      `json:"cpu"`
	RAM        RAMInfo      `json:"ram"`
	GPUs       []GPUInfo    `json:"gpus,omitempty"`
	Storage    StorageInfo  `json:"storage"`
	Display    DisplayInfo  `json:"display"`
	WiFi       WiFiInfo     `json:"wifi,omitempty"`
	Bluetooth  BTInfo       `json:"bluetooth"`
	Ethernet   EthernetInfo `json:"ethernet"`
	Battery    BatteryInfo  `json:"battery"`
	Webcam     WebcamInfo   `json:"webcam"`
	Features   FeaturesInfo `json:"features"`
}

// CPUInfo describes the installed processor.
type CPUInfo struct {
	Name              string `json:"name"`
	Cores             int    `json:"cores"`
	Threads           int    `json:"threads"`
	MaxClockMHz       int    `json:"maxClockMHz"`
	SocketDesignation string `json:"socketDesignation,omitempty"`
}

// RAMInfo describes installed physical memory.
type RAMInfo struct {
	TotalGiB    float64     `json:"totalGiB"`
	ReadableGB  int         `json:"readableGB"`
	ModuleCount int         `json:"moduleCount"`
	Modules     []RAMModule `json:"modules,omitempty"`
}

// RAMModule describes a single physical memory module.
type RAMModule struct {
	Slot               int     `json:"slot"`
	CapacityGiB        float64 `json:"capacityGiB"`
	Manufacturer       string  `json:"manufacturer,omitempty"`
	PartNumber         string  `json:"partNumber,omitempty"`
	SerialNumber       string  `json:"serialNumber,omitempty"`
	SpeedMHz           int     `json:"speedMHz,omitempty"`
	ConfiguredSpeedMHz int     `json:"configuredSpeedMHz,omitempty"`
	DeviceLocator      string  `json:"deviceLocator,omitempty"`
	BankLabel          string  `json:"bankLabel,omitempty"`
	MemoryType         string  `json:"memoryType,omitempty"`
}

// GPUInfo describes a GPU / video controller.
type GPUInfo struct {
	Name          string  `json:"name"`
	Vendor        string  `json:"vendor,omitempty"`
	DriverVersion string  `json:"driverVersion,omitempty"`
	VRAMGiB       float64 `json:"vramGiB,omitempty"`
	IsIntegrated  bool    `json:"isIntegrated,omitempty"`
}

// StorageInfo contains all detected storage devices.
type StorageInfo struct {
	Disks       []DiskInfo   `json:"disks,omitempty"`
	SystemDrive *DriveInfo   `json:"systemDrive,omitempty"`
}

// DiskInfo describes a single physical disk.
type DiskInfo struct {
	Index     int     `json:"index"`
	Model     string  `json:"model"`
	SizeGiB   float64 `json:"sizeGiB"`
	SizeGB    int     `json:"sizeGB"`
	BusType   BusType `json:"busType"`
	MediaType string  `json:"mediaType,omitempty"`
	IsSystem  bool    `json:"isSystem"`
}

// DriveInfo describes the Windows system drive partition.
type DriveInfo struct {
	Drive      string  `json:"drive"`
	FileSystem string  `json:"fileSystem,omitempty"`
	SizeGiB    float64 `json:"sizeGiB,omitempty"`
	FreeGiB    float64 `json:"freeGiB,omitempty"`
}

// DisplayInfo describes the built-in display.
type DisplayInfo struct {
	SizeInches          float64 `json:"sizeInches,omitempty"`
	WidthMm             int     `json:"widthMm,omitempty"`
	HeightMm            int     `json:"heightMm,omitempty"`
	MaxResolution       string  `json:"maxResolution,omitempty"`
	RefreshHz           int     `json:"refreshHz,omitempty"`
	IsTouchscreen       bool    `json:"isTouchscreen"`
	TouchscreenDetected bool    `json:"touchscreenDetected"`
	BrightnessNits      string  `json:"brightnessNits,omitempty"`
}

// WiFiInfo describes the Wi-Fi adapter.
type WiFiInfo struct {
	AdapterName   string   `json:"adapterName,omitempty"`
	Generation    string   `json:"generation,omitempty"`
	Radios        []string `json:"radios,omitempty"`
	DriverVendor  string   `json:"driverVendor,omitempty"`
	DriverVersion string   `json:"driverVersion,omitempty"`
	MACAddress    string   `json:"macAddress,omitempty"`
}

// BTInfo describes Bluetooth hardware.
type BTInfo struct {
	Present       bool   `json:"present"`
	AdapterName   string `json:"adapterName,omitempty"`
	DriverVersion string `json:"driverVersion,omitempty"`
}

// EthernetInfo describes the Ethernet adapter.
type EthernetInfo struct {
	Present     bool   `json:"present"`
	AdapterName string `json:"adapterName,omitempty"`
	SpeedMbps   int    `json:"speedMbps,omitempty"`
}

// BatteryInfo describes battery health and capacity.
type BatteryInfo struct {
	Present               bool    `json:"present"`
	DesignCapacitymWh     int     `json:"designCapacitymWh,omitempty"`
	FullChargeCapacitymWh int     `json:"fullChargeCapacitymWh,omitempty"`
	HealthPct             float64 `json:"healthPct,omitempty"`
	CycleCount            int     `json:"cycleCount,omitempty"`
	Chemistry             string  `json:"chemistry,omitempty"`
	CurrentChargePercent  int     `json:"currentChargePercent,omitempty"`
	IsCharging            bool    `json:"isCharging,omitempty"`
	Source                string  `json:"source,omitempty"` // which WMI classes were queried
}

// WebcamInfo describes the integrated webcam.
type WebcamInfo struct {
	Present    bool   `json:"present"`
	DeviceName string `json:"deviceName,omitempty"`
	DeviceID   string `json:"deviceId,omitempty"`
}

// FeatureState describes a single detected optional hardware feature.
type FeatureState struct {
	Detected bool   `json:"detected"`
	Source   string `json:"source,omitempty"`
	Name     string `json:"name,omitempty"`
	Note     string `json:"note,omitempty"`
}

// FeaturesInfo describes optional hardware features.
// Legacy bool fields are preserved for backwards-compatible JSON output.
// Rich FeatureState fields (Webcam, IRCamera, etc.) carry provenance details.
type FeaturesInfo struct {
	// Legacy bool fields (used in listing generation).
	KeyboardBacklight  bool `json:"keyboardBacklight"`
	FingerprintReader  bool `json:"fingerprintReader"`
	NFCReader          bool `json:"nfcReader"`
	ThunderboltPresent bool `json:"thunderboltPresent,omitempty"`
	SmartCardReader    bool `json:"smartCardReader,omitempty"`

	// Rich provenance fields populated by features.Detect().
	Webcam            FeatureState `json:"webcam,omitempty"`
	IRCamera          FeatureState `json:"irCamera,omitempty"`
	Touchscreen       FeatureState `json:"touchscreen,omitempty"`
	FingerprintDetail FeatureState `json:"fingerprintDetail,omitempty"`
	BacklitKeyboard   FeatureState `json:"backlitKeyboard,omitempty"`
	SmartCardDetail   FeatureState `json:"smartCardDetail,omitempty"`
	NFC               FeatureState `json:"nfc,omitempty"`
}

// ---------------------------------------------------------------------------
// OS
// ---------------------------------------------------------------------------

// OSInfo describes the installed Windows operating system.
type OSInfo struct {
	Product        string `json:"product"`
	DisplayVersion string `json:"displayVersion,omitempty"`
	Version        string `json:"version,omitempty"`
	Build          int    `json:"build,omitempty"`
	UBR            int    `json:"ubr,omitempty"`
	InstalledAt    string `json:"installedAt,omitempty"`
	ShortName      string `json:"shortName,omitempty"`
}

// ---------------------------------------------------------------------------
// WWAN
// ---------------------------------------------------------------------------

// WWANInfo is the top-level WWAN section. Elevated to top-level (not under hardware)
// because it combines runtime detection with metadata enrichment.
type WWANInfo struct {
	// CapableChassisKnown is populated by metadata enrichment from config.json.
	// true = PSREF confirms this model series can have WWAN.
	// false = PSREF says no WWAN option.
	// nil = no metadata available.
	CapableChassisKnown *bool `json:"wwanCapableChassisKnown"`

	// AntennasDetected is physical antenna evidence. nil = not attempted.
	AntennasDetected *bool `json:"wwanAntennasDetected"`

	// ModemDetected is true if a WWAN modem was found during the runtime detection sweep.
	ModemDetected bool `json:"wwanModemDetected"`

	// SimSlotPresent is true if a SIM slot hardware device was detected.
	SimSlotPresent bool `json:"wwanSimSlotPresent"`

	// SimInserted is true if a SIM card is currently inserted. Requires ModemDetected.
	SimInserted bool `json:"wwanSimInserted"`

	// Confidence is the overall confidence level for this machine's WWAN status.
	Confidence WWANConfidence `json:"wwanConfidence"`

	// Devices contains all WWAN devices found during the detection sweep.
	// Always an array (never null) — empty array when no devices found.
	Devices []WWANDevice `json:"wwanDevices"`

	// Override holds an operator-supplied manual override of the detection result.
	Override *WWANOverride `json:"wwanOverride"`

	// Notes is a free-text description of the WWAN detection outcome.
	Notes string `json:"wwanNotes,omitempty"`
}

// WWANDevice describes a single detected WWAN modem device.
type WWANDevice struct {
	DeviceID        string            `json:"deviceId"`
	Name            string            `json:"name"`
	Description     string            `json:"description,omitempty"`
	Provider        string            `json:"provider,omitempty"`
	Manufacturer    string            `json:"manufacturer,omitempty"`
	BusType         DeviceBusType     `json:"type"`
	VendorID        string            `json:"vendorId,omitempty"`
	ProductID       string            `json:"productId,omitempty"`
	PCIClass        string            `json:"pciClass,omitempty"`
	DriverState     string            `json:"driverState,omitempty"`
	ConfidenceLevel WWANConfidence    `json:"confidenceLevel"`
	DetectionMethod string            `json:"detectionMethod"`
	RawEvidence     map[string]string `json:"rawEvidence,omitempty"`
}

// WWANOverride holds an operator-supplied manual override.
type WWANOverride struct {
	Value        bool   `json:"value"`
	Reason       string `json:"reason"`
	Operator     string `json:"operator,omitempty"`
	OverriddenAt string `json:"overriddenAt"`
}

// ---------------------------------------------------------------------------
// Condition
// ---------------------------------------------------------------------------

// Condition holds operator-entered cosmetic and functional condition grades.
type Condition struct {
	Grade              ConditionGrade `json:"grade"`
	ForPartsNotWorking bool           `json:"forPartsNotWorking"`
	Note               string         `json:"note,omitempty"`
	CapturedAt         string         `json:"capturedAt,omitempty"`
	CapturedBy         string         `json:"capturedBy,omitempty"`
	Parts              ConditionParts `json:"parts"`
}

// ConditionParts holds individual part grades.
type ConditionParts struct {
	Lid      ConditionGrade `json:"lid"`
	Back     ConditionGrade `json:"back"`
	Sides    ConditionGrade `json:"sides"`
	Keyboard ConditionGrade `json:"keyboard"`
	Trackpad ConditionGrade `json:"trackpad"`
	Screen   ConditionGrade `json:"screen"`
}

// ---------------------------------------------------------------------------
// Metadata
// ---------------------------------------------------------------------------

// Metadata holds enrichment data from the GitHub-hosted catalog.
// Populated by the `inventory enrich` command.
type Metadata struct {
	EnrichedAt             string      `json:"enrichedAt,omitempty"`
	EnrichedBy             string      `json:"enrichedBy,omitempty"`
	Source                 MetadataSource `json:"source,omitempty"`
	SourceURL              string      `json:"sourceUrl,omitempty"`
	CacheFile              string      `json:"cacheFile,omitempty"`
	ModelFound             bool        `json:"modelFound"`
	Manufacturer           string      `json:"manufacturer,omitempty"`
	ModelGenericName       string      `json:"modelGenericName,omitempty"`
	YearOfRelease          int         `json:"yearOfRelease,omitempty"`
	Dimensions             *Dimensions `json:"dimensions,omitempty"`
	Weight                 *Weight     `json:"weight,omitempty"`
	ScreenBrightnessNits   string      `json:"screenBrightnessNits,omitempty"`
	WWANCapableChassisKnown *bool      `json:"wwanCapableChassisKnown,omitempty"`
	SimSlotPotential       bool        `json:"simSlotPotential,omitempty"`
	TouchscreenPotential   bool        `json:"touchscreenPotential,omitempty"`
	Ports                  []PortOption `json:"ports,omitempty"`
}

// Dimensions holds physical machine dimensions from the catalog.
type Dimensions struct {
	WidthCm  float64 `json:"widthCm,omitempty"`
	DepthCm  float64 `json:"depthCm,omitempty"`
	HeightCm float64 `json:"heightCm,omitempty"`
	WidthIn  float64 `json:"widthIn,omitempty"`
	DepthIn  float64 `json:"depthIn,omitempty"`
	HeightIn float64 `json:"heightIn,omitempty"`
}

// Weight holds machine weight data from the catalog.
type Weight struct {
	Kg    float64 `json:"kg,omitempty"`
	Lbs   float64 `json:"lbs,omitempty"`
	Notes string  `json:"notes,omitempty"`
}

// PortOption describes a port or slot option from the catalog.
type PortOption struct {
	Enabled bool   `json:"enabled"`
	Name    string `json:"name"`
	Count   int    `json:"count,omitempty"`
	Notes   string `json:"notes,omitempty"`
}

// ---------------------------------------------------------------------------
// Listing
// ---------------------------------------------------------------------------

// Listing holds the generated eBay listing fields.
// Populated by `inventory generate`.
type Listing struct {
	Title       string        `json:"title,omitempty"`
	// Subtitle contains raw HTML entities (e.g. &bull;).
	// The HTML renderer MUST insert this verbatim — do NOT HTML-escape.
	Subtitle    string        `json:"subtitle,omitempty"`
	Included    []string      `json:"included,omitempty"`
	Notes       []string      `json:"notes,omitempty"`
	Shipping    *ShippingInfo `json:"shipping,omitempty"`
	GeneratedAt string        `json:"generatedAt,omitempty"`
	HTMLPath    string        `json:"htmlPath,omitempty"`
}

// ShippingInfo holds configurable shipping options.
// Resolves the legacy $10 vs $23 express post inconsistency.
type ShippingInfo struct {
	FreePostLabel        string  `json:"freePostLabel,omitempty"`
	ExpressPostLabel     string  `json:"expressPostLabel,omitempty"`
	ExpressPostFeeAUD    float64 `json:"expressPostFeeAUD,omitempty"`
	LocalPickupAvailable bool    `json:"localPickupAvailable,omitempty"`
	LocalPickupLocation  string  `json:"localPickupLocation,omitempty"`
}

// DefaultShipping returns the default shipping configuration.
func DefaultShipping() ShippingInfo {
	return ShippingInfo{
		FreePostLabel:        "Free Parcel Post (Australia Post)",
		ExpressPostLabel:     "Express Post (Australia Post)",
		ExpressPostFeeAUD:    10.00,
		LocalPickupAvailable: true,
		LocalPickupLocation:  "Newtown, NSW",
	}
}
