# Data Model

Phase 2 Design — 2026-05-28.
Replaces the Phase 1 draft.

---

## Design Goals

1. Single canonical JSON format for all stages of the pipeline (capture, enrich, generate).
2. Every field has a defined type, required/optional status, and allowed values.
3. Schema is versioned from day one (`schemaVersion: int`).
4. The format must be capable of importing all 12 Lenovo models from legacy `config.json`.
5. WWAN detection must distinguish three independent states: chassis-capable, antenna-present, modem-installed.
6. The three legacy HTML bugs (double `&bull;`, `VeryGood` spacing, HDD label) are fixed by design in this schema and its consumers.

---

## Top-Level Envelope

```json
{
  "schemaVersion": 1,
  "capturedAt": "2026-05-28T10:00:00Z",
  "tool": {
    "name": "inventory",
    "version": "0.1.0",
    "platform": "windows/amd64",
    "capturedBy": "operator-username"
  },
  "machine": { ... },
  "hardware": { ... },
  "os": { ... },
  "wwan": { ... },
  "condition": { ... },
  "metadata": { ... },
  "listing": { ... }
}
```

### Envelope Fields

| Field | Type | Required | Notes |
|-------|------|----------|-------|
| `schemaVersion` | int | yes | Always `1` for this generation. Increment for breaking changes. |
| `capturedAt` | string (RFC3339) | yes | UTC timestamp when `inventory capture` was run. |
| `tool.name` | string | yes | Always `"inventory"`. |
| `tool.version` | string | yes | Semver string of the tool binary. |
| `tool.platform` | string | yes | GOOS/GOARCH e.g. `"windows/amd64"`. |
| `tool.capturedBy` | string | optional | OS username of operator, if available. |

---

## Machine Identity Section

```json
"machine": {
  "manufacturer": "Lenovo",
  "model": "ThinkPad T580",
  "systemSKUNumber": "20L9001MUS",
  "machineType": "20L9",
  "serial": "PF26X6RQ",
  "family": "ThinkPad",
  "skuSource": "Win32_ComputerSystem.SystemSKUNumber"
}
```

### Machine Fields

| Field | Type | Required | Notes |
|-------|------|----------|-------|
| `manufacturer` | string | yes | From `Win32_ComputerSystem.Manufacturer`. Normalized (OEM placeholders removed). |
| `model` | string | yes | From `Win32_ComputerSystem.Model`. |
| `systemSKUNumber` | string | yes | **Canonical Lenovo ID.** From `Win32_ComputerSystem.SystemSKUNumber`. e.g. `"20L9001MUS"`. This is the config.json lookup key. |
| `machineType` | string | optional | First 4 characters of `systemSKUNumber`. e.g. `"20L9"`. Populated automatically. |
| `serial` | string | yes | From `Win32_BIOS.SerialNumber`. Used for output file naming. |
| `family` | string | optional | e.g. `"ThinkPad"`, `"ThinkBook"`, `"IdeaPad"`. Derived from model name where detectable. |
| `skuSource` | string | yes | Which WMI field resolved the SKU (records which fallback was used). Enum: `"Win32_ComputerSystem.SystemSKUNumber"` \| `"Win32_ComputerSystemProduct.IdentifyingNumber"` \| `"Win32_ComputerSystemProduct.Version"` \| `"Win32_BaseBoard.Product"` \| `"unknown"`. |

**Priority for `systemSKUNumber` resolution (from `PcInventoryTool` pattern):**
1. `Win32_ComputerSystem.SystemSKUNumber` (preferred — full part number)
2. `Win32_ComputerSystemProduct.IdentifyingNumber`
3. `Win32_ComputerSystemProduct.Version`
4. `Win32_BaseBoard.Product` (may return only 4-digit type, e.g. `20L9`)

**Normalization rules (WMI placeholder strings treated as absent):**
- `"System Product Name"` → null
- `"To Be Filled By O.E.M."` → null
- `"Default string"` → null

---

## Hardware Section

```json
"hardware": {
  "cpu": { ... },
  "ram": { ... },
  "gpus": [ ... ],
  "storage": { ... },
  "display": { ... },
  "wifi": { ... },
  "bluetooth": { ... },
  "ethernet": { ... },
  "battery": { ... },
  "webcam": { ... },
  "features": { ... }
}
```

### CPU

```json
"cpu": {
  "name": "Intel Core i7-8550U",
  "cores": 4,
  "threads": 8,
  "maxClockMHz": 4000,
  "socketDesignation": "U3E1"
}
```

| Field | Type | Required | Notes |
|-------|------|----------|-------|
| `name` | string | yes | From `Win32_Processor.Name`. Display-normalized (remove `Intel(R)`, replace `Core(TM)` with `Core`, remove ` CPU`, collapse double spaces). |
| `cores` | int | yes | `Win32_Processor.NumberOfCores` |
| `threads` | int | yes | `Win32_Processor.NumberOfLogicalProcessors` |
| `maxClockMHz` | int | yes | `Win32_Processor.MaxClockSpeed` |
| `socketDesignation` | string | optional | `Win32_Processor.SocketDesignation` |

### RAM

```json
"ram": {
  "totalGiB": 15.89,
  "readableGB": 16,
  "moduleCount": 2,
  "modules": [
    {
      "slot": 0,
      "capacityGiB": 8.0,
      "manufacturer": "Samsung",
      "partNumber": "M471A1K43CB1-CTD",
      "serialNumber": "1234ABCD",
      "speedMHz": 2400,
      "configuredSpeedMHz": 2400,
      "deviceLocator": "ChannelA-DIMM0",
      "bankLabel": "BANK 0",
      "memoryType": "DDR4"
    }
  ]
}
```

| Field | Type | Required | Notes |
|-------|------|----------|-------|
| `totalGiB` | float64 | yes | Sum of all module capacities in GiB (exact). |
| `readableGB` | int | yes | Marketed GB (normalized via size table: 230-245→256, 450-490→512, 900-990→1024, 1800-1980→2048). |
| `moduleCount` | int | yes | Number of physical modules detected. |
| `modules[].slot` | int | yes | Zero-based slot index. |
| `modules[].capacityGiB` | float64 | yes | Module capacity in GiB. |
| `modules[].manufacturer` | string | optional | DRAM manufacturer name. |
| `modules[].partNumber` | string | optional | DRAM part number. |
| `modules[].serialNumber` | string | optional | Module serial. May be omitted from listing for privacy. |
| `modules[].speedMHz` | int | optional | Rated speed. |
| `modules[].configuredSpeedMHz` | int | optional | Actual configured speed. |
| `modules[].deviceLocator` | string | optional | DIMM slot label from SMBIOS. |
| `modules[].bankLabel` | string | optional | Bank label from SMBIOS. |
| `modules[].memoryType` | string | optional | e.g. `"DDR4"`, `"DDR5"`, `"LPDDR4X"`. |

### GPUs

```json
"gpus": [
  {
    "name": "Intel UHD Graphics 620",
    "vendor": "Intel",
    "driverVersion": "27.20.100.8681",
    "vramGiB": 0.5,
    "isIntegrated": true
  },
  {
    "name": "NVIDIA GeForce MX150",
    "vendor": "NVIDIA",
    "driverVersion": "27.21.14.6589",
    "vramGiB": 2.0,
    "isIntegrated": false
  }
]
```

| Field | Type | Required | Notes |
|-------|------|----------|-------|
| `name` | string | yes | `Win32_VideoController.Name`. |
| `vendor` | string | optional | Derived from name (Intel/NVIDIA/AMD). |
| `driverVersion` | string | optional | `Win32_VideoController.DriverVersion`. |
| `vramGiB` | float64 | optional | `Win32_VideoController.AdapterRAM` converted from bytes to GiB. May be unreliable for integrated GPUs. |
| `isIntegrated` | bool | optional | `true` for Intel/AMD iGPU, `false` for discrete. Heuristic. |

### Storage

```json
"storage": {
  "disks": [
    {
      "index": 0,
      "model": "Samsung MZNLN512HAJQ-000H1",
      "sizeGiB": 476.94,
      "sizeGB": 512,
      "busType": "NVMe",
      "mediaType": "SSD",
      "isSystem": true
    }
  ],
  "systemDrive": {
    "drive": "C:",
    "fileSystem": "NTFS",
    "sizeGiB": 476.94,
    "freeGiB": 200.5
  }
}
```

| Field | Type | Required | Notes |
|-------|------|----------|-------|
| `disks[].index` | int | yes | Zero-based disk index. |
| `disks[].model` | string | yes | Disk model string. From `Win32_DiskDrive.Model` or `MSFT_PhysicalDisk.FriendlyName`. |
| `disks[].sizeGiB` | float64 | yes | Exact size in GiB. |
| `disks[].sizeGB` | int | yes | Marketed GB (normalized via same size table as RAM). |
| `disks[].busType` | string | yes | **Enum: `"NVMe"` \| `"SATA"` \| `"HDD"` \| `"USB"` \| `"Unknown"`**. NVMe = M.2 NVMe SSD. SATA = 2.5" or M.2 SATA SSD. HDD = mechanical hard drive. Bug fix: the legacy tool always emitted `"HDD"` regardless of actual type. |
| `disks[].mediaType` | string | optional | `"SSD"` \| `"HDD"` \| `"Unknown"`. From `MSFT_PhysicalDisk.MediaType`. |
| `disks[].isSystem` | bool | yes | `true` if this disk contains the Windows system drive. |
| `systemDrive.drive` | string | yes | Drive letter e.g. `"C:"`. |
| `systemDrive.fileSystem` | string | optional | e.g. `"NTFS"`. |
| `systemDrive.sizeGiB` | float64 | optional | Partition size in GiB. |
| `systemDrive.freeGiB` | float64 | optional | Free space in GiB. |

**Storage size normalization table (GiB to marketed GB):**

| GiB range | Marketed GB |
|-----------|------------|
| 230–245 | 256 |
| 450–490 | 512 |
| 900–990 | 1024 |
| 1800–1980 | 2048 |

Preserved from `eBayListingGenerator` business logic.

### Display

```json
"display": {
  "sizeInches": 15.6,
  "widthMm": 345,
  "heightMm": 194,
  "maxResolution": "1920x1080",
  "refreshHz": 60,
  "isTouchscreen": false,
  "touchscreenDetected": false,
  "brightnessNits": null
}
```

| Field | Type | Required | Notes |
|-------|------|----------|-------|
| `sizeInches` | float64 | optional | Computed from `widthMm`/`heightMm` via Pythagorean. Source: `root\WMI WmiMonitorBasicDisplayParams.MaxHorizontalImageSize` and `MaxVerticalImageSize` (in cm, multiply by 10 to get mm). |
| `widthMm` | int | optional | Physical display width in mm from EDID. |
| `heightMm` | int | optional | Physical display height in mm from EDID. |
| `maxResolution` | string | optional | e.g. `"1920x1080"`. From `Win32_VideoController.CurrentHorizontalResolution` + `CurrentVerticalResolution`. |
| `refreshHz` | int | optional | From `Win32_VideoController.CurrentRefreshRate`. |
| `isTouchscreen` | bool | yes | Runtime-detected touchscreen hardware (HID multitouch device found). |
| `touchscreenDetected` | bool | yes | Same as `isTouchscreen`; kept as explicit detection flag for clarity. |
| `brightnessNits` | string | optional | Populated from metadata enrichment (config.json `screenBrightnessNits`). Not detectable at runtime. Example: `"250 / 300 / 500"`. |

### Wi-Fi

```json
"wifi": {
  "adapterName": "Intel(R) Wireless-AC 8265",
  "generation": "Wi-Fi 5 (802.11ac)",
  "radios": ["802.11b", "802.11g", "802.11n", "802.11ac"],
  "driverVendor": "Intel Corporation",
  "driverVersion": "21.40.5.1",
  "macAddress": null
}
```

| Field | Type | Required | Notes |
|-------|------|----------|-------|
| `adapterName` | string | optional | Adapter name from `Win32_NetworkAdapter`. |
| `generation` | string | optional | Human label: `"Wi-Fi 4 (802.11n)"`, `"Wi-Fi 5 (802.11ac)"`, `"Wi-Fi 6 (802.11ax)"`, `"Wi-Fi 6E"`, `"Wi-Fi 7"`. |
| `radios` | []string | optional | All supported 802.11 protocols. Derived from adapter name. |
| `driverVendor` | string | optional | From `Win32_PnPSignedDriver.ProviderName`. |
| `driverVersion` | string | optional | From `Win32_PnPSignedDriver.DriverVersion`. |
| `macAddress` | string | optional | Optional; may be omitted for privacy. |

### Bluetooth

```json
"bluetooth": {
  "present": true,
  "adapterName": "Intel(R) Wireless Bluetooth(R)",
  "driverVersion": "22.120.0.3"
}
```

| Field | Type | Required | Notes |
|-------|------|----------|-------|
| `present` | bool | yes | `true` if Bluetooth device found in `Win32_PnPEntity`. |
| `adapterName` | string | optional | Device name. |
| `driverVersion` | string | optional | Driver version. |

### Ethernet

```json
"ethernet": {
  "present": true,
  "adapterName": "Intel(R) Ethernet Connection (4) I219-V",
  "speedMbps": 1000
}
```

| Field | Type | Required | Notes |
|-------|------|----------|-------|
| `present` | bool | yes | `true` if non-virtual Ethernet adapter detected in `Win32_NetworkAdapter` (AdapterType = `"Ethernet 802.3"`, excluding virtual/loopback). |
| `adapterName` | string | optional | Adapter name. |
| `speedMbps` | int | optional | Max speed in Mbps. |

### Battery

```json
"battery": {
  "present": true,
  "designCapacitymWh": 24000,
  "fullChargeCapacitymWh": 21500,
  "healthPct": 89.58,
  "cycleCount": 142,
  "chemistry": "LIon"
}
```

| Field | Type | Required | Notes |
|-------|------|----------|-------|
| `present` | bool | yes | `false` for desktop/tower machines. |
| `designCapacitymWh` | int | optional | From `root\WMI BatteryStaticData.DesignedCapacity` (mWh). |
| `fullChargeCapacitymWh` | int | optional | From `root\WMI BatteryFullChargedCapacity.FullChargedCapacity` (mWh). |
| `healthPct` | float64 | optional | Computed: `(fullChargeCapacitymWh / designCapacitymWh) * 100`. Rounded to 2dp. |
| `cycleCount` | int | optional | From `root\WMI BatteryCycleCount.CycleCount`. |
| `chemistry` | string | optional | e.g. `"LIon"`, `"LiPolymer"`. From `Win32_Battery.Chemistry`. |

### Webcam

```json
"webcam": {
  "present": true,
  "deviceName": "Integrated Camera",
  "deviceId": "USB\\VID_04F2&PID_B627"
}
```

| Field | Type | Required | Notes |
|-------|------|----------|-------|
| `present` | bool | yes | `true` if a camera/imaging device found in `Win32_PnPEntity`. |
| `deviceName` | string | optional | Device name. |
| `deviceId` | string | optional | PnP DeviceID for reference. |

### Features

```json
"features": {
  "keyboardBacklight": true,
  "fingerprintReader": true,
  "nfcReader": false,
  "thunderboltPresent": true,
  "smartCardReader": false
}
```

| Field | Type | Required | Notes |
|-------|------|----------|-------|
| `keyboardBacklight` | bool | yes | Detected via Lenovo WMI (`root\WMI LENOVO_KEYBOARD_LIGHT`) or keyboard device enumeration. |
| `fingerprintReader` | bool | yes | `Win32_PnPEntity` name search for "fingerprint" or "biometric". |
| `nfcReader` | bool | yes | `Win32_PnPEntity` name search for "NFC" or "Near Field". |
| `thunderboltPresent` | bool | optional | Thunderbolt host controller device found. |
| `smartCardReader` | bool | optional | Smart card reader device found. Distinct from SIM slot. |

---

## WWAN Section

This is the most important and most detailed section. WWAN is elevated to a top-level section (not nested under `hardware`) because it requires cross-referencing between runtime detection and metadata, and the result affects the listing in critical ways.

```json
"wwan": {
  "wwanCapableChassisKnown": true,
  "wwanAntennasDetected": null,
  "wwanModemDetected": true,
  "wwanSimSlotPresent": true,
  "wwanSimInserted": false,
  "wwanConfidence": "confirmed",
  "wwanDevices": [
    {
      "deviceId": "USB\\VID_1199&PID_9091&REV_0006",
      "name": "Sierra Wireless EM7455 Qualcomm Snapdragon X7 LTE-A",
      "description": "Sierra Wireless EM7455",
      "provider": "Sierra Wireless, Incorporated",
      "manufacturer": "Sierra Wireless, Incorporated",
      "type": "USB",
      "vendorId": "1199",
      "productId": "9091",
      "pciClass": null,
      "confidenceLevel": "confirmed",
      "detectionMethod": "Win32_PnPEntity+GetNetAdapter"
    }
  ],
  "wwanOverride": null,
  "wwanNotes": "Sierra Wireless EM7455 detected and confirmed via multiple methods."
}
```

### WWAN Fields

| Field | Type | Required | Notes |
|-------|------|----------|-------|
| `wwanCapableChassisKnown` | bool or null | yes | From metadata enrichment (config.json). `true` = PSREF confirms this model series can have WWAN. `false` = PSREF says no WWAN option. `null` = no metadata available to determine. |
| `wwanAntennasDetected` | bool or null | optional | Physical antenna evidence. `true` = antenna wires detected (ACPI/BIOS path). `null` = detection not attempted or not possible on this platform. |
| `wwanModemDetected` | bool | yes | Whether a WWAN modem/card is physically present and detectable by the OS. `false` if no device found across all detection methods. |
| `wwanSimSlotPresent` | bool | yes | `true` if a SIM slot hardware device is present (smart card reader named "SIM" or similar, or registry key). |
| `wwanSimInserted` | bool | yes | `true` if a SIM card is currently inserted in the slot. `false` if slot present but empty. Requires modem detected. |
| `wwanConfidence` | string | yes | **Enum — see values below.** |
| `wwanDevices` | []WWANDevice | yes | Array of all detected WWAN devices (may be empty). |
| `wwanOverride` | WWANOverride or null | optional | Manual override set by operator. |
| `wwanNotes` | string | optional | Free-text notes about WWAN status. |

**`wwanConfidence` Enum Values:**

| Value | Meaning |
|-------|---------|
| `"confirmed"` | Modem device found and positively identified as WWAN via at least two independent detection methods (e.g. Win32_PnPEntity + GetNetAdapter both agree). Driver installed and device operational. |
| `"likely"` | Modem device found by one method OR device found but driver not fully installed (device present in PnP tree but no network adapter). Known vendor ID matches WWAN vendor list. |
| `"possible"` | A device with WWAN-suggesting name was found but could not be confirmed (e.g., device disabled in BIOS, driver issue, or name matches pattern but vendor ID is ambiguous). |
| `"unknown"` | Insufficient information to make a determination. Detection was not attempted, machine has no metadata, or all detection methods returned ambiguous results. |
| `"absent"` | All detection methods found no WWAN hardware. Chassis metadata says model is not WWAN-capable OR metadata says capable but no hardware found after full detection sweep. |

**`wwanDevices[]` item fields:**

| Field | Type | Required | Notes |
|-------|------|----------|-------|
| `deviceId` | string | yes | Full PnP DeviceID string from `Win32_PnPEntity.DeviceID`. |
| `name` | string | yes | Device name. |
| `description` | string | optional | Device description. |
| `provider` | string | optional | Driver provider. |
| `manufacturer` | string | optional | Hardware manufacturer. |
| `type` | string | yes | Bus type: `"PCI"` \| `"USB"` \| `"SDIO"` \| `"Unknown"`. |
| `vendorId` | string | optional | Hex vendor ID extracted from DeviceID (e.g. `"1199"` for Sierra Wireless). |
| `productId` | string | optional | Hex product ID extracted from DeviceID. |
| `pciClass` | string | optional | PCI class code if type=PCI (e.g. `"0702"` for modem, `"0780"` for communication controller). |
| `confidenceLevel` | string | yes | Per-device confidence: `"confirmed"` \| `"likely"` \| `"possible"`. |
| `detectionMethod` | string | yes | How this device was found (e.g. `"Win32_PnPEntity"`, `"GetNetAdapter"`, `"netsh-mbn"`, `"registry"`). Multiple methods may be joined with `"+"`. |

**`wwanOverride` object (optional, set by operator):**

```json
"wwanOverride": {
  "value": true,
  "reason": "Operator visually confirmed WWAN card present; driver not installed",
  "operator": "danijel",
  "overriddenAt": "2026-05-28T14:30:00Z"
}
```

| Field | Type | Required | Notes |
|-------|------|----------|-------|
| `value` | bool | yes | Operator's confirmed WWAN present/absent judgment. |
| `reason` | string | yes | Free text explanation. |
| `operator` | string | optional | Operator username. |
| `overriddenAt` | string (RFC3339) | yes | When override was applied. |

---

## OS Section

```json
"os": {
  "product": "Windows 10 Pro",
  "displayVersion": "22H2",
  "version": "10.0.19045",
  "build": 19045,
  "ubr": 3570,
  "installedAt": "2023-05-15T08:30:00Z",
  "shortName": "Win10 Pro"
}
```

| Field | Type | Required | Notes |
|-------|------|----------|-------|
| `product` | string | yes | Full product name from registry `HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\ProductName`. |
| `displayVersion` | string | optional | e.g. `"22H2"`. From `DisplayVersion` registry key. |
| `version` | string | optional | e.g. `"10.0.19045"`. |
| `build` | int | optional | Build number (integer). |
| `ubr` | int | optional | Update Build Revision from `UBR` registry key. |
| `installedAt` | string (RFC3339) | optional | From `InstallDate` registry key converted from Unix epoch. |
| `shortName` | string | optional | Display-normalized short name for eBay title. Mapping: `"Windows 10 Pro"` → `"Win10 Pro"`, `"Windows 11 Home"` → `"Win11 Home"`, etc. |

---

## Condition Section

```json
"condition": {
  "grade": "Good",
  "forPartsNotWorking": false,
  "note": "Minor scuff on lid near hinge.",
  "capturedAt": "2026-05-28T10:15:00Z",
  "capturedBy": "danijel",
  "parts": {
    "lid": "Good",
    "back": "Good",
    "sides": "VeryGood",
    "keyboard": "Good",
    "trackpad": "VeryGood",
    "screen": "Excellent"
  }
}
```

### Condition Fields

| Field | Type | Required | Notes |
|-------|------|----------|-------|
| `grade` | string | yes | Overall grade. Computed as the worst-scoring part grade. **Enum:** `"Excellent"` \| `"VeryGood"` \| `"Good"` \| `"Fair"` \| `"ForParts"`. Note: stored as `"VeryGood"` (camelCase) in JSON. The HTML generator must render it as `"Very Good"` with a space — this is the fix for the legacy `VeryGood` bug. |
| `forPartsNotWorking` | bool | yes | If `true`, `grade` is forced to `"ForParts"` regardless of parts grades. |
| `note` | string or null | optional | Free-text operator note. |
| `capturedAt` | string (RFC3339) | optional | When condition was entered. |
| `capturedBy` | string | optional | Operator username. |
| `parts.lid` | string | yes | Grade enum value (see above). |
| `parts.back` | string | yes | Grade enum value. |
| `parts.sides` | string | yes | Grade enum value. |
| `parts.keyboard` | string | yes | Grade enum value. |
| `parts.trackpad` | string | yes | Grade enum value. |
| `parts.screen` | string | yes | Grade enum value. |

**Grade scoring for worst-part calculation:**

| Grade | Score |
|-------|-------|
| Excellent | 5 |
| VeryGood | 4 |
| Good | 3 |
| Fair | 2 |
| ForParts | 1 |

Overall grade = part with lowest score.

**Bug fix note**: The legacy `ConditionGrade.VeryGood` enum serialized as `"VeryGood"` and was rendered without a space in the HTML output. This was patched via `gsed` post-processing. In the new system: JSON stores `"VeryGood"` (stable machine-readable key). The HTML renderer maps this to the display string `"Very Good"` via a lookup table. No post-processing required.

---

## Metadata Section

Populated by the `inventory enrich` command from the GitHub-hosted `config.json` catalog.

```json
"metadata": {
  "enrichedAt": "2026-05-28T10:05:00Z",
  "enrichedBy": "inventory/0.1.0",
  "source": "github",
  "sourceUrl": "https://raw.githubusercontent.com/owner/repo/main/config.json",
  "cacheFile": "~/.inventory/metadata.json",
  "modelFound": true,
  "manufacturer": "Lenovo",
  "modelGenericName": "T580 ThinkPad (type 20L9, 20LA)",
  "yearOfRelease": 2018,
  "dimensions": {
    "widthCm": 36.58,
    "depthCm": 25.28,
    "heightCm": 2.02,
    "widthIn": 14.4,
    "depthIn": 9.95,
    "heightIn": 0.8
  },
  "weight": {
    "kg": 1.95,
    "lbs": 4.29,
    "notes": "Starting at 1.95 kg for integrated graphics model"
  },
  "screenBrightnessNits": "220 / 250 / 300",
  "wwanCapableChassisKnown": true,
  "simSlotPotential": true,
  "touchscreenPotential": false,
  "ports": [
    {
      "enabled": true,
      "name": "USB-A (USB 3.0 / 3.1 Gen 1)",
      "count": 1,
      "notes": "5Gbps"
    },
    {
      "enabled": true,
      "name": "Nano-SIM slot",
      "count": 1,
      "notes": "WWAN models only"
    }
  ]
}
```

### Metadata Fields

| Field | Type | Required | Notes |
|-------|------|----------|-------|
| `enrichedAt` | string (RFC3339) | yes | When enrichment was applied. |
| `enrichedBy` | string | yes | Tool + version that did enrichment. |
| `source` | string | yes | `"github"` \| `"local-cache"` \| `"none"`. |
| `sourceUrl` | string | optional | Raw URL of the catalog file used. |
| `cacheFile` | string | optional | Local cache file path. |
| `modelFound` | bool | yes | `true` if `systemSKUNumber` found in catalog. `false` triggers PSREF warning. |
| `manufacturer` | string | optional | From catalog. |
| `modelGenericName` | string | optional | From catalog. e.g. `"T580 ThinkPad (type 20L9, 20LA)"`. Used in listing title. |
| `yearOfRelease` | int | optional | From catalog. |
| `dimensions.widthCm` | float64 | optional | From catalog. |
| `dimensions.depthCm` | float64 | optional | From catalog. |
| `dimensions.heightCm` | float64 | optional | From catalog. |
| `dimensions.widthIn` | float64 | optional | From catalog. |
| `dimensions.depthIn` | float64 | optional | From catalog. |
| `dimensions.heightIn` | float64 | optional | From catalog. |
| `weight.kg` | float64 | optional | From catalog. |
| `weight.lbs` | float64 | optional | From catalog. |
| `weight.notes` | string | optional | Weight notes from catalog. |
| `screenBrightnessNits` | string | optional | From catalog. May be a range e.g. `"220 / 250 / 300"`. |
| `wwanCapableChassisKnown` | bool | optional | True if catalog confirms this model series supports WWAN. This value is also mirrored into `wwan.wwanCapableChassisKnown`. |
| `simSlotPotential` | bool | optional | True if catalog says model may have SIM slot. |
| `touchscreenPotential` | bool | optional | True if catalog says model may have touchscreen. |
| `ports[]` | []PortOption | optional | Port list from catalog. Used in listing if operator confirms. |

**PSREF Warning behavior**: When `metadata.modelFound = false`, the tool prints:

```
WARNING:
No metadata found for machine type 20L9001MUS.

Please retrieve specifications from Lenovo PSREF and add a metadata entry.

Detected:
  T580 ThinkPad (type 20L9, 20LA)
  Machine type: 20L9
  Serial: PF26X6RQ
```

---

## Listing Section

Populated by the `inventory generate` command. May be partially pre-filled after `inventory enrich`.

```json
"listing": {
  "title": "Lenovo T580 ThinkPad (type 20L9, 20LA) (Model 20L9001MUS) - Core i7-8550U / 16GB RAM / 512GB NVMe SSD / Win10 Pro",
  "subtitle": "15.6\" display &bull; max 1920x1080 &bull; 2 GPU(s) &bull; Windows 10 Pro 22H2",
  "included": [
    "Laptop only",
    "Generic 65W USB-C AU Power adapter / charger"
  ],
  "notes": [
    "Windows is activated using an OEM license. Changes to Windows activation status depends on your Microsoft account / licensing and is not guaranteed.",
    "Photos form part of the description."
  ],
  "shipping": {
    "freePostLabel": "Free Parcel Post (Australia Post)",
    "expressPostLabel": "Express Post (Australia Post)",
    "expressPostFeeAUD": 23.00,
    "localPickupAvailable": true,
    "localPickupLocation": "Newtown, NSW"
  },
  "generatedAt": "2026-05-28T10:20:00Z",
  "htmlPath": "./output/PF26X6RQ.html"
}
```

### Listing Fields

| Field | Type | Required | Notes |
|-------|------|----------|-------|
| `title` | string | optional | eBay listing title. Max 80 chars for eBay. Generated by `HeadlineBuilder`. Format: `{Manufacturer} {modelGenericName} (Model {systemSKUNumber}) - {cpu} / {ram} / {storage} / {os}`. **Bug fix**: uses `busType` to determine `NVMe SSD` / `SATA SSD` / `HDD` label rather than hardcoding `HDD`. |
| `subtitle` | string | optional | eBay listing subtitle. Contains HTML entities (`&bull;`). The generator must NOT HTML-escape this field before template insertion. **Bug fix**: subtitle is stored with raw HTML entities and inserted verbatim into the template. |
| `included[]` | []string | optional | List of included items. Defaults applied by generator. |
| `notes[]` | []string | optional | Listing notes. Defaults applied by generator. |
| `shipping.freePostLabel` | string | optional | Free post shipping label. |
| `shipping.expressPostLabel` | string | optional | Express post shipping label. |
| `shipping.expressPostFeeAUD` | float64 | optional | Express post fee. Configurable (resolves the legacy `$10` vs `$23` inconsistency). |
| `shipping.localPickupAvailable` | bool | optional | Whether local pickup is offered. |
| `shipping.localPickupLocation` | string | optional | Pickup location. Default `"Newtown, NSW"`. |
| `generatedAt` | string (RFC3339) | optional | When HTML was last generated. |
| `htmlPath` | string or null | optional | Path to the generated HTML file. |

**eBay title format:**
```
{Manufacturer} {modelGenericName} (Model {systemSKUNumber}) - {cpu} / {readableGB}GB RAM / {sizeGB}GB {busType label} / {os.shortName}
```

**busType display label mapping:**
- `"NVMe"` → `"NVMe SSD"`
- `"SATA"` → `"SATA SSD"`
- `"HDD"` → `"HDD"`
- `"Unknown"` → `"SSD"` (safer default than `"HDD"`)

---

## Complete JSON Examples

### Example 1: Machine with confirmed WWAN modem (Sierra Wireless EM7455)

```json
{
  "schemaVersion": 1,
  "capturedAt": "2026-05-28T09:00:00Z",
  "tool": {
    "name": "inventory",
    "version": "0.1.0",
    "platform": "windows/amd64",
    "capturedBy": "danijel"
  },
  "machine": {
    "manufacturer": "Lenovo",
    "model": "ThinkPad T580",
    "systemSKUNumber": "20L9001MUS",
    "machineType": "20L9",
    "serial": "PF26X6RQ",
    "family": "ThinkPad",
    "skuSource": "Win32_ComputerSystem.SystemSKUNumber"
  },
  "hardware": {
    "cpu": {
      "name": "Intel Core i7-8550U",
      "cores": 4,
      "threads": 8,
      "maxClockMHz": 4000
    },
    "ram": {
      "totalGiB": 15.89,
      "readableGB": 16,
      "moduleCount": 2,
      "modules": []
    },
    "gpus": [
      {
        "name": "Intel UHD Graphics 620",
        "vendor": "Intel",
        "isIntegrated": true
      }
    ],
    "storage": {
      "disks": [
        {
          "index": 0,
          "model": "Samsung MZNLN512HAJQ-000H1",
          "sizeGiB": 476.94,
          "sizeGB": 512,
          "busType": "NVMe",
          "mediaType": "SSD",
          "isSystem": true
        }
      ],
      "systemDrive": {
        "drive": "C:",
        "fileSystem": "NTFS",
        "sizeGiB": 476.94,
        "freeGiB": 210.0
      }
    },
    "display": {
      "sizeInches": 15.6,
      "maxResolution": "1920x1080",
      "refreshHz": 60,
      "isTouchscreen": false,
      "touchscreenDetected": false
    },
    "wifi": {
      "adapterName": "Intel(R) Wireless-AC 8265",
      "generation": "Wi-Fi 5 (802.11ac)",
      "radios": ["802.11b", "802.11g", "802.11n", "802.11ac"]
    },
    "bluetooth": { "present": true },
    "ethernet": { "present": true },
    "battery": {
      "present": true,
      "designCapacitymWh": 24000,
      "fullChargeCapacitymWh": 21450,
      "healthPct": 89.38,
      "cycleCount": 142
    },
    "webcam": { "present": true },
    "features": {
      "keyboardBacklight": true,
      "fingerprintReader": true,
      "nfcReader": false
    }
  },
  "os": {
    "product": "Windows 10 Pro",
    "displayVersion": "22H2",
    "build": 19045,
    "shortName": "Win10 Pro"
  },
  "wwan": {
    "wwanCapableChassisKnown": true,
    "wwanAntennasDetected": null,
    "wwanModemDetected": true,
    "wwanSimSlotPresent": true,
    "wwanSimInserted": false,
    "wwanConfidence": "confirmed",
    "wwanDevices": [
      {
        "deviceId": "USB\\VID_1199&PID_9091&REV_0006",
        "name": "Sierra Wireless EM7455 Qualcomm Snapdragon X7 LTE-A",
        "description": "Sierra Wireless EM7455",
        "provider": "Sierra Wireless, Incorporated",
        "manufacturer": "Sierra Wireless, Incorporated",
        "type": "USB",
        "vendorId": "1199",
        "productId": "9091",
        "confidenceLevel": "confirmed",
        "detectionMethod": "Win32_PnPEntity+GetNetAdapter"
      }
    ],
    "wwanOverride": null,
    "wwanNotes": "Sierra Wireless EM7455 detected and confirmed via Win32_PnPEntity and Get-NetAdapter. SIM slot present, no SIM inserted."
  },
  "condition": {
    "grade": "Good",
    "forPartsNotWorking": false,
    "note": "Minor scuff on lid near hinge.",
    "capturedAt": "2026-05-28T09:05:00Z",
    "parts": {
      "lid": "Good",
      "back": "Good",
      "sides": "VeryGood",
      "keyboard": "Good",
      "trackpad": "VeryGood",
      "screen": "Excellent"
    }
  },
  "metadata": {
    "enrichedAt": "2026-05-28T09:06:00Z",
    "source": "github",
    "modelFound": true,
    "modelGenericName": "T580 ThinkPad (type 20L9, 20LA)",
    "yearOfRelease": 2018,
    "screenBrightnessNits": "220 / 250 / 300",
    "wwanCapableChassisKnown": true,
    "simSlotPotential": true
  },
  "listing": {
    "title": "Lenovo T580 ThinkPad (type 20L9, 20LA) (Model 20L9001MUS) - Core i7-8550U / 16GB RAM / 512GB NVMe SSD / Win10 Pro",
    "subtitle": "15.6\" display &bull; max 1920x1080 &bull; Intel UHD 620 &bull; Windows 10 Pro 22H2 &bull; WWAN LTE"
  }
}
```

### Example 2: Machine with no WWAN detected

```json
{
  "schemaVersion": 1,
  "capturedAt": "2026-05-28T11:00:00Z",
  "tool": { "name": "inventory", "version": "0.1.0", "platform": "windows/amd64" },
  "machine": {
    "manufacturer": "Lenovo",
    "model": "ThinkPad X1 Carbon Gen 9",
    "systemSKUNumber": "20XW001CAU",
    "machineType": "20XW",
    "serial": "MP2XXXXX",
    "family": "ThinkPad",
    "skuSource": "Win32_ComputerSystem.SystemSKUNumber"
  },
  "hardware": {
    "cpu": { "name": "Intel Core i5-1145G7", "cores": 4, "threads": 8, "maxClockMHz": 4400 },
    "ram": { "totalGiB": 15.5, "readableGB": 16, "moduleCount": 1, "modules": [] },
    "storage": {
      "disks": [
        {
          "index": 0,
          "model": "SK hynix PC711 NVMe 512GB",
          "sizeGiB": 476.94,
          "sizeGB": 512,
          "busType": "NVMe",
          "mediaType": "SSD",
          "isSystem": true
        }
      ]
    },
    "display": { "sizeInches": 14.0, "maxResolution": "1920x1200", "isTouchscreen": false }
  },
  "os": { "product": "Windows 11 Pro", "displayVersion": "23H2", "build": 22631, "shortName": "Win11 Pro" },
  "wwan": {
    "wwanCapableChassisKnown": true,
    "wwanAntennasDetected": null,
    "wwanModemDetected": false,
    "wwanSimSlotPresent": false,
    "wwanSimInserted": false,
    "wwanConfidence": "absent",
    "wwanDevices": [],
    "wwanOverride": null,
    "wwanNotes": "No WWAN modem detected. Chassis is WWAN-capable (PSREF confirmed) but this unit has no modem installed."
  },
  "condition": {
    "grade": "Excellent",
    "forPartsNotWorking": false,
    "parts": {
      "lid": "Excellent", "back": "Excellent", "sides": "Excellent",
      "keyboard": "Excellent", "trackpad": "Excellent", "screen": "Excellent"
    }
  },
  "metadata": {
    "enrichedAt": "2026-05-28T11:01:00Z",
    "source": "github",
    "modelFound": true,
    "modelGenericName": "X1 Carbon 9th Gen ThinkPad (type 20XW, 20XX)",
    "yearOfRelease": 2021,
    "screenBrightnessNits": "400 / 500",
    "wwanCapableChassisKnown": true,
    "simSlotPotential": true
  }
}
```

### Example 3: WWAN-capable chassis, no modem card installed (antenna-ready slot)

This is the most common field scenario: machine type supports WWAN (from PSREF), but this unit shipped without the modem card.

```json
{
  "schemaVersion": 1,
  "capturedAt": "2026-05-28T12:00:00Z",
  "tool": { "name": "inventory", "version": "0.1.0", "platform": "windows/amd64" },
  "machine": {
    "manufacturer": "Lenovo",
    "model": "ThinkPad T14s Gen 1",
    "systemSKUNumber": "20T0003FAU",
    "machineType": "20T0",
    "serial": "R90XXXXX",
    "skuSource": "Win32_ComputerSystem.SystemSKUNumber"
  },
  "wwan": {
    "wwanCapableChassisKnown": true,
    "wwanAntennasDetected": null,
    "wwanModemDetected": false,
    "wwanSimSlotPresent": false,
    "wwanSimInserted": false,
    "wwanConfidence": "absent",
    "wwanDevices": [],
    "wwanOverride": null,
    "wwanNotes": "PSREF confirms T14s Gen 1 (20T0) supports WWAN option, but no WWAN modem or SIM slot detected on this unit. Unit likely shipped without WWAN card. The M.2 WWAN slot in chassis may be physically present but empty."
  }
}
```

### Example 4: Legacy-imported machine with unknown WWAN status

Produced by `inventory migrate-legacy` when importing from three-TXT-file format. WWAN was never detected in legacy workflow.

```json
{
  "schemaVersion": 1,
  "capturedAt": "2024-01-15T00:00:00Z",
  "tool": {
    "name": "inventory",
    "version": "0.1.0",
    "platform": "windows/amd64",
    "capturedBy": "migrate-legacy"
  },
  "machine": {
    "manufacturer": "Lenovo",
    "model": "ThinkPad T590",
    "systemSKUNumber": "20N5S2M600",
    "machineType": "20N5",
    "serial": "PC1XXXXX",
    "skuSource": "legacy-txt-parse"
  },
  "wwan": {
    "wwanCapableChassisKnown": true,
    "wwanAntennasDetected": null,
    "wwanModemDetected": false,
    "wwanSimSlotPresent": false,
    "wwanSimInserted": false,
    "wwanConfidence": "unknown",
    "wwanDevices": [],
    "wwanOverride": null,
    "wwanNotes": "Imported from legacy TXT format. WWAN detection was not performed during original capture. Run 'inventory enrich' on an active Windows session to detect WWAN hardware."
  }
}
```

---

## Legacy Compatibility Notes

### The 12 Lenovo models from config.json

The new schema can import all entries from the legacy `config.json`. Mapping:

| Legacy key | `machine.systemSKUNumber` | `metadata.modelGenericName` |
|------------|--------------------------|----------------------------|
| `20S6S0WU00` | `20S6S0WU00` | T15 Gen 1 ThinkPad (type 20S6, 20S7) |
| `20U30014AU` | `20U30014AU` | L15 ThinkPad (type 20U3) |
| `20N5S2M600` | `20N5S2M600` | T590 ThinkPad (type 20N4, 20N5) |
| `20XWS01X00` | `20XWS01X00` | X1 Carbon Gen 9 ThinkPad (type 20XW) |
| `20W4007DAU` | `20W4007DAU` | T15 Gen 2 ThinkPad (type 20W4) |
| `20NQS05A00` | `20NQS05A00` | ThinkPad X390 Yoga (type 20NQ) |
| `20N6S01X00` | `20N6S01X00` | P53s (Type 20N6, 20N7) |
| `20STS0RA00` | `20STS0RA00` | P15 Gen 1 (type 20ST, 20SU) |
| `20W6004PAU` | `20W6004PAU` | P15s Gen 2 (Type 20W6, 20W7) |
| `20NXS03L00` | `20NXS03L00` | T490s ThinkPad (type 20NX, 20NY) |
| `20NXS00U00` | `20NXS00U00` | T490s ThinkPad (type 20NX, 20NY) |
| `20VE` | `20VE` | ThinkBook 15 G2 ITL (type 20VE) |
| `20L9001MUS` | `20L9001MUS` | T580 ThinkPad (type 20L9, 20LA) |
| `20T40027AU` | `20T40027AU` | P15s Gen 1 ThinkPad (type 20T4, 20T5) |
| `20T0003FAU` | `20T0003FAU` | T14s Gen 1 ThinkPad Intel (type 20T0, 20T1) |
| `20R3001YAU` | `20R3001YAU` | L13 ThinkPad (type 20R3) |

Note: `20VE` is an unusual 4-character key that matches a 4-digit machine type only. The new schema handles this correctly as the `machineType` field.

### Legacy Bug Fixes — Fixed by Design

All three known HTML generation bugs from the legacy system are addressed at the schema and renderer level:

1. **Double `&bull;` encoding** (was: `&amp;bull;` in output, fixed by `gsed`):
   - New design: `listing.subtitle` stores raw HTML entities (`&bull;`). The HTML renderer inserts `listing.subtitle` verbatim into the template without HTML-escaping. The template token replacement is type-aware: data values are escaped, subtitle is not.

2. **`VeryGood` rendered without space** (was: `"VeryGood"` in output, fixed by `gsed`):
   - New design: `condition.grade` and `condition.parts.*` store `"VeryGood"` (JSON camelCase key, machine-readable). The HTML renderer has a lookup table mapping `"VeryGood"` → `"Very Good"` for all display purposes. No post-processing required.

3. **HDD label hardcoded** (was: `512GB HDD` for all SSDs, bug in `HeadlineBuilder.BuildTitle()`):
   - New design: `hardware.storage.disks[].busType` is an enum (`"NVMe"` \| `"SATA"` \| `"HDD"`). The title builder uses the `busType` display label mapping to produce correct strings (`"NVMe SSD"`, `"SATA SSD"`, `"HDD"`).
