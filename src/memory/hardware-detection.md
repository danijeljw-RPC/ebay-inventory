# Hardware Detection

Phase 1 Discovery — completed 2026-05-28.

---

## How Each Legacy Tool Detects Hardware

### PcInventoryTool (identity only)

Uses `System.Management` (WMI) via `DeviceIdentityReader.GetWindowsDeviceIdentity()`.

| Field | WMI Source | Priority |
|-------|-----------|----------|
| Manufacturer | `Win32_ComputerSystem.Manufacturer` | Primary |
| Model | `Win32_ComputerSystem.Model` | Primary |
| ModelCode | `Win32_ComputerSystem.SystemSKUNumber` | Primary |
| ModelCode (fallback 1) | `Win32_ComputerSystemProduct.IdentifyingNumber` | Fallback |
| ModelCode (fallback 2) | `Win32_ComputerSystemProduct.Version` | Fallback |
| ModelCode (fallback 3) | `Win32_ComputerSystemProduct.Name` | Fallback |
| Serial | `Win32_BIOS.SerialNumber` | Primary |

**Normalization**: The following WMI values are treated as absent (null):
- `"System Product Name"`
- `"To Be Filled By O.E.M."`
- `"Default string"`

**Important**: `Win32_ComputerSystem.SystemSKUNumber` is the best source for the Lenovo model code (e.g. `20L9001MUS`). It matches the format used in `config.json`. This is the correct approach.

### PcDumpTool (identity + WinSAT; hardware stubs)

Uses `System.Management` (WMI) via `WindowsCaptureService`.

| Field | WMI Source |
|-------|-----------|
| Manufacturer | `Win32_ComputerSystem.Manufacturer` |
| Model | `Win32_ComputerSystem.Model` |
| ModelCode | `Win32_BaseBoard.Product` |
| Serial | `Win32_BIOS.SerialNumber` |
| CPU name | `Win32_Processor.Name` |
| CPU cores | `Win32_Processor.NumberOfCores` |
| CPU threads | `Win32_Processor.NumberOfLogicalProcessors` |
| CPU max MHz | `Win32_Processor.MaxClockSpeed` |
| WinSAT CPU score | `Win32_WinSAT.CPUScore` |
| WinSAT D3D score | `Win32_WinSAT.D3DScore` |
| WinSAT disk score | `Win32_WinSAT.DiskScore` |
| WinSAT graphics score | `Win32_WinSAT.GraphicsScore` |
| WinSAT memory score | `Win32_WinSAT.MemoryScore` |
| WinSAT WinSPR level | `Win32_WinSAT.WinSPRLevel` |

**Note**: RAM, Storage, GPU, and Windows OS capture are stub placeholders (comments only) in `WindowsCaptureService.cs`. These exist only as method stubs.

**Note**: PcDumpTool uses `Win32_BaseBoard.Product` for ModelCode. This may return different values than `Win32_ComputerSystem.SystemSKUNumber`. For Lenovo machines, `SystemSKUNumber` is more reliable for obtaining the full model part number (e.g. `20L9001MUS`).

### eBayListingGenerator (parses pre-produced TXT files)

Does not perform hardware detection directly. Parses TXT files produced by an external capture process. The INI-section format expected:

```ini
[Windows]
Build=19045
UBR=3570
InstalledUtc=2023-05-15T08:30:00Z

[CPU]
Count=1

[CPU.0]
Name=Intel(R) Core(TM) i7-8550U CPU @ 1.80GHz
NumberOfCores=4
NumberOfLogicalProcessors=8
MaxClockMHz=4000

[RAM]
ModuleCount=2

[RAM.Module.0]
CapacityBytes=8589934592
CapacityGiB=8.0
Manufacturer=Samsung
PartNumber=M471A1K43CB1-CTD
SerialNumber=1234ABCD
SpeedMHz=2400
ConfiguredSpeedMHz=2400
DeviceLocator=ChannelA-DIMM0
BankLabel=BANK 0

[Disk.Physical.0]
Model=Samsung MZNLN512HAJQ-000H1
InterfaceType=NVMe
SizeGiB=476.94

[Disk.SystemDrive]
Drive=C:
FileSystem=NTFS
SizeGiB=476.94
FreeGiB=200.5

[GPU]
Count=2

[GPU.0]
Name=Intel UHD Graphics 620
Vendor=Intel
DriverVersion=27.20.100.8681
VramGiB=0.5

[GPU.1]
Name=NVIDIA GeForce MX150
Vendor=NVIDIA
DriverVersion=27.21.14.6589
VramGiB=2.0
```

Plus a Wi-Fi YAML-style block:
```
Wi-Fi:
  generation: Wi-Fi 5 (802.11ac)
  radios: 802.11b 802.11g 802.11n 802.11ac
  driver: Intel Corporation
```

Or INI-style Wi-Fi:
```ini
[WiFi]
Vendor=Intel Corporation
DriverVersion=21.40.5.1
```

---

## WWAN / LTE / 3G Detection (Critical Business Requirement)

### Current Status: NOT IMPLEMENTED

**None of the three legacy tools performs runtime WWAN hardware detection.** WWAN information is only available via static config.json metadata (`hasWwanPotential`, `hasSimSlotPotential`), which indicates what the model series is *capable of*, not whether *this specific unit* has a WWAN card installed.

### Why This Matters

A given ThinkPad model may be sold with or without a WWAN card. Two units with the same model code (e.g. `20L9001MUS`) may differ:
- Unit A: has WWAN card + SIM tray + antennas → `hasWwan: true`
- Unit B: no WWAN card → `hasWwan: false`

This distinction affects:
- The eBay listing description (WWAN capability section)
- The listing price
- The buyer's purchasing decision

### Recommended Detection Approach (Windows)

**Method 1: WMI — Win32_NetworkAdapter**
```
SELECT Name, Description, AdapterType FROM Win32_NetworkAdapter
WHERE AdapterType = 'Wireless'
```
Look for adapter names containing: "Mobile", "WWAN", "LTE", "3G", "4G", "Wireless WAN", "Sierra Wireless", "Qualcomm", "Huawei", "Telit", "Fibocom", "Ericsson".

**Method 2: WMI — Win32_PnPEntity**
```
SELECT Name, Description, DeviceID FROM Win32_PnPEntity
WHERE Name LIKE '%WWAN%' OR Name LIKE '%LTE%' OR Name LIKE '%Mobile Broadband%'
```

**Method 3: PowerShell — Get-NetAdapter**
```powershell
Get-NetAdapter | Where-Object { $_.InterfaceDescription -match 'WWAN|LTE|Mobile|Cellular' }
```

**Method 4: Device Manager — PCI/USB device IDs**
Known WWAN PCI vendor IDs:
- Sierra Wireless: `1199`
- Qualcomm (many Lenovo WWAN cards): `05C6`
- Fibocom: `2CB7`
- Telit: `1BC7`

**Method 5: Registry**
WWAN interfaces often appear under:
`HKLM\SYSTEM\CurrentControlSet\Services\wwan`
or
`HKLM\SYSTEM\CurrentControlSet\Control\Class\{4d36e972-e325-11ce-bfc1-08002be10318}`

**Recommended implementation**: Combine Methods 1 and 2. If either returns WWAN-related adapters, set `hardware.wwan.detected = true` and capture adapter name. Cross-reference with `metadata.wwanPotential` from config.json and flag if there is a mismatch.

### WWAN Model Reference in config.json

Currently, WWAN capability is indicated in config.json port lists with entries like:
```json
{
  "enabled": true,
  "name": "Nano-SIM slot",
  "count": 1,
  "notes": "WWAN models only"
}
```

The `MobileDataRef` in `ModelReference` also carries:
- `hasSimSlotPotential` — model series may have SIM slot
- `hasWwanPotential` — model series may have WWAN card
- `notes` — free text

This is only ever populated from static config data in `OutputEnricher.ApplyModelReference()`.

---

## Lenovo Machine Type Identifier Capture

### Format
Lenovo machine type codes follow the pattern `20XXXXXXXX` — a 10-character alphanumeric string:
- First 4 characters: machine type (e.g. `20L9`)
- Remaining characters: model variant + region (e.g. `001MUS`)

Examples in config.json:
- `20L9001MUS` — T580, US model
- `20S6S0WU00` — T15 Gen 1
- `20XW001CAU` — X1 Carbon Gen 9, AU model

### Correct WMI Source

**`Win32_ComputerSystem.SystemSKUNumber`** is the correct primary source.

From `DeviceIdentityReader.cs` (PcInventoryTool):
```csharp
var computerSystem = QueryFirst(
    "SELECT Manufacturer, Model, SystemSKUNumber FROM Win32_ComputerSystem");
var modelCode = Normalize(ReadString(computerSystem, "SystemSKUNumber") ?? ...);
```

**`Win32_BaseBoard.Product`** (used in PcDumpTool) may return different values. For some Lenovo machines it returns the 4-digit type code only (e.g. `20L9`) rather than the full 10-character part number. This can cause config.json lookup failures.

### Recommended Approach for New Tool

Query both sources and apply priority:
1. `Win32_ComputerSystem.SystemSKUNumber` — preferred (full part number)
2. `Win32_ComputerSystemProduct.IdentifyingNumber` — fallback 1
3. `Win32_ComputerSystemProduct.Version` — fallback 2
4. `Win32_BaseBoard.Product` — fallback 3

If the resolved code is 4 characters (machine type only, e.g. `20L9`), attempt to match against the 4-character prefix of known model codes in config.json, and display the PSREF warning.

---

## Battery Detection

### Legacy approach (eBayListingGenerator TXT parsing)
From `_normalized.txt` file keys:
- `Battery_HealthPct` — percentage (e.g. `89.6`)
- `Battery_Design_mWh` — design capacity in mWh
- `Battery_Full_mWh` — full charge capacity in mWh
- `Battery_CycleCount` — integer

### Recommended WMI approach (Windows)
```
SELECT DesignCapacity, FullChargeCapacity, CycleCount FROM Win32_Battery
```
Note: `Win32_Battery` may not expose mWh values directly. More detailed data available via:
```
SELECT * FROM BatteryStaticData, BatteryFullChargedCapacity, BatteryCycleCount
```
from the WMI namespace `root\WMI`.

Also available via PowerShell:
```powershell
$b = Get-WmiObject -Namespace root\WMI -Class BatteryStaticData
$b = Get-WmiObject -Namespace root\WMI -Class BatteryFullChargedCapacity
```

---

## Display Detection

### Legacy approach (eBayListingGenerator TXT parsing)
From `_normalized.txt` file keys:
- `Display_MaxResolution` — e.g. `1920x1080`
- `Display_RefreshHz` — e.g. `60`
- `Display_ScreenSizeInches` — e.g. `15.6`

### Recommended WMI approach (Windows)
- `Win32_DesktopMonitor` — may return generic/incorrect values for internal displays
- `Win32_VideoController` — video mode resolution
- Registry `HKLM\SYSTEM\CurrentControlSet\Control\Video\...\0000\DefaultSettings.*` — resolution

Screen size is harder to get reliably from WMI. Options:
- `Win32_DesktopMonitor.MonitorManufacturer` + EDID parsing
- PowerShell `Get-PnpDevice` with EDID data
- WMI `root\WMI WmiMonitorBasicDisplayParams` — physical size in mm, compute inches

---

## Storage Detection

### Legacy INI sections
```
[Disk.Physical.0]
Model=...
InterfaceType=NVMe|SATA|Unknown
SizeGiB=476.94
```

### Recommended WMI approach (Windows)
```
SELECT Model, Size, MediaType, BusType FROM Win32_DiskDrive
```
- `MediaType`: "Removable Media", "Fixed hard disk media", "External hard disk media"
- `BusType` from `MSFT_PhysicalDisk` (requires `Storage` namespace): 17=NVMe, 11=SATA

Via PowerShell:
```powershell
Get-PhysicalDisk | Select-Object FriendlyName, Size, BusType, MediaType
```

---

## Features Not Currently Detected

The following features are mentioned in CLAUDE.md requirements but have no detection logic in any legacy tool:

| Feature | WLAN? | Detection Approach |
|---------|-------|-------------------|
| WWAN card | No | Win32_NetworkAdapter / Win32_PnPEntity (see above) |
| Fingerprint reader | No | Win32_PnPEntity name search |
| Keyboard backlight | No | Registry or ACPI/WMI vendor-specific |
| Touchscreen | No | Win32_PnPDevice — HID multitouch |
| NFC reader | No | Win32_PnPEntity name search |
| Bluetooth | No | Win32_PnPEntity / Win32_SystemDriver |
| Webcam | No | Win32_PnPEntity name search |
| WLAN (WiFi) | Partial | Win32_NetworkAdapter; full in legacy via adapter name |
| Ethernet | No | Win32_NetworkAdapter AdapterType=Ethernet 802.3 |

### Touchscreen Detection
```csharp
// Win32_PnPEntity search
SELECT Name, Description FROM Win32_PnPEntity
WHERE Description LIKE '%HID-compliant touch%' OR Name LIKE '%Touchscreen%'
```

### Fingerprint Reader Detection
```csharp
SELECT Name FROM Win32_PnPEntity
WHERE Name LIKE '%fingerprint%' OR Name LIKE '%biometric%'
```

### Keyboard Backlight
Lenovo-specific: Check for `LENOVO_KEYBOARD_LIGHT` in WMI `root\WMI` namespace, or check device manager for backlit keyboard device.

---

## Admin Requirement

Confirmed in `PcDumpTool/Support/AdminGuard.cs`:
```csharp
using var identity = WindowsIdentity.GetCurrent();
var principal = new WindowsPrincipal(identity);
return principal.IsInRole(WindowsBuiltInRole.Administrator);
```

WMI queries like `Win32_WinSAT` and `root\WMI` battery/disk queries require elevation. The new Go tool should check for admin before running capture and provide a clear error message with instructions to re-run as Administrator.

---

## Notes on Platform Strategy

- All hardware capture currently Windows-only
- macOS stubs exist but are `NotSupportedException`
- For macOS, the equivalent would use `system_profiler` CLI tool and/or `ioreg` — these are available as subprocess calls without special permissions
- The new Go tool should implement macOS capture in a future phase
