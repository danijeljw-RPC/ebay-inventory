# WWAN Detection Strategy

Phase 2 Design — 2026-05-28.
New document.

---

## Overview

WWAN (Wireless Wide Area Network) detection is the most critical and most complex hardware detection requirement in this project. None of the three legacy tools perform runtime WWAN detection — all three rely solely on static model metadata to say a chassis "may support WWAN", which is insufficient for listing purposes.

This document defines the complete detection strategy for the Go implementation.

The fundamental business requirement is to distinguish three independent states:

1. **Chassis-capable**: Does the model series support a WWAN card at all? (From PSREF/metadata)
2. **Antenna-present**: Does this physical unit have WWAN antennas routed? (Harder to detect)
3. **Modem-installed**: Is a WWAN modem card actually present in the M.2 slot? (Primary runtime check)

These are independent: a unit can be chassis-capable with antennas but no card; or can have a card installed in a chassis not listed as WWAN-capable.

---

## WMI Sources to Query

### 1. Win32_PnPEntity (Primary)

Most reliable catch-all. Every WWAN modem, whether PCI or USB, appears here.

```powershell
Get-WmiObject -Class Win32_PnPEntity |
  Where-Object {
    $_.Name -match 'WWAN|LTE|LTE-A|Mobile Broadband|Wireless WAN|Cellular|3G|4G|5G' -or
    $_.Description -match 'WWAN|LTE|Mobile Broadband|Wireless WAN|Cellular' -or
    $_.ClassGuid -eq '{4d36e96d-e325-11ce-bfc1-08002be10318}'
  } |
  Select-Object Name, Description, DeviceID, ClassGuid, Service, Status |
  ConvertTo-Json
```

**ClassGuid values relevant to WWAN:**
- `{4d36e96d-e325-11ce-bfc1-08002be10318}` — Modem class (legacy)
- `{4d36e972-e325-11ce-bfc1-08002be10318}` — Net (network adapters, includes WWAN)
- `{6bdd1fc6-810f-11d0-bec7-08002be2092f}` — Image (cameras — avoid)
- `{50dd5230-ba8a-11d1-bf5d-0000f805f530}` — SmartCardReader — some SIM slots appear here

**Name/Description filter patterns (case-insensitive):**
- `WWAN` — direct match
- `LTE` — LTE modem
- `LTE-A` — LTE Advanced
- `Mobile Broadband` — Windows standard naming
- `Wireless WAN` — common in Lenovo naming
- `Cellular` — some manufacturers
- `Sierra Wireless` — brand name in device name
- `Fibocom` — brand name
- `Ericsson` — older Lenovo WWAN modems
- `Qualcomm MDM` — Qualcomm modem chipset strings
- `Huawei` — some Huawei modem strings
- `EM7` — Sierra Wireless EM7xxx family
- `EM75` — Sierra Wireless
- `L850` — Fibocom L850-GL
- `FM350` — Fibocom FM350-GL
- `DW5` — Dell DW5xxx branded modems

**Exclusion patterns (avoid false positives):**
- `Bluetooth` — never a WWAN device
- `Wi-Fi` / `Wireless LAN` — never WWAN
- `GPS` / `GNSS` — GPS modules (some Lenovo models have these separately)
- `Location Sensor` — GPS, not WWAN
- `Virtual` — virtual adapters
- `VMware` / `Hyper-V` / `VirtualBox` — hypervisor adapters

### 2. Win32_NetworkAdapter (Secondary)

Catches WWAN modems that have active network adapter drivers installed.

```powershell
Get-WmiObject -Class Win32_NetworkAdapter |
  Where-Object {
    $_.AdapterType -match 'Wireless' -and (
      $_.Name -match 'WWAN|LTE|Mobile Broadband|Cellular|Wireless WAN' -or
      $_.Description -match 'WWAN|LTE|Mobile Broadband'
    )
  } |
  Select-Object Name, Description, AdapterType, MACAddress, NetConnectionID |
  ConvertTo-Json
```

Note: This only catches devices with an installed driver. A WWAN card with no driver installed (or BIOS-disabled) will NOT appear here. Always check `Win32_PnPEntity` first.

### 3. Get-NetAdapter (PowerShell Networking)

Modern PowerShell cmdlet that may catch WWAN adapters the WMI `Win32_NetworkAdapter` misses.

```powershell
Get-NetAdapter |
  Where-Object {
    $_.InterfaceDescription -match 'WWAN|LTE|Mobile Broadband|Cellular|Wireless WAN' -or
    $_.MediaType -eq 'WWAN'
  } |
  Select-Object Name, InterfaceDescription, MediaType, Status |
  ConvertTo-Json
```

`MediaType -eq 'WWAN'` is the most reliable indicator when present.

### 4. netsh mbn (Mobile Broadband)

Queries the Windows Mobile Broadband subsystem directly. Only works if a modem is present AND has a driver.

```
netsh mbn show interfaces
```

Output: either `There are N mobile broadband interface(s) on the system.` (with details) or an error/empty result.

Parse via Go `os/exec` — capture stdout. If `n > 0`, confirmed WWAN present.

### 5. Win32_PnPSignedDriver (Driver Check)

Look for drivers associated with known WWAN vendors.

```powershell
Get-WmiObject -Class Win32_PnPSignedDriver |
  Where-Object {
    $_.ProviderName -match 'Sierra Wireless|Fibocom|Ericsson|Qualcomm|Huawei|Telit' -and
    $_.DeviceName -match 'WWAN|LTE|Mobile Broadband|Modem'
  } |
  Select-Object DeviceName, ProviderName, DriverVersion |
  ConvertTo-Json
```

### 6. Win32_USBHub and Related

Some WWAN modems appear as USB composite devices.

```powershell
Get-WmiObject -Class Win32_PnPEntity |
  Where-Object { $_.DeviceID -match '^USB\\VID_(1199|2CB7|1BC7|05C6|12D1|1E0E|2C7C)' } |
  Select-Object Name, Description, DeviceID, Status |
  ConvertTo-Json
```

This queries by USB Vendor ID directly (see vendor IDs below).

### 7. Win32_SmartCardReader (SIM Slot Detection)

SIM slots on ThinkPads often appear as smart card readers.

```powershell
Get-WmiObject -Class Win32_SmartCardReader |
  Select-Object Name, DeviceID |
  ConvertTo-Json
```

Additionally check `Win32_PnPEntity` for smart card reader class:
```powershell
Get-WmiObject -Class Win32_PnPEntity |
  Where-Object { $_.ClassGuid -eq '{50dd5230-ba8a-11d1-bf5d-0000f805f530}' } |
  Select-Object Name, Description, DeviceID |
  ConvertTo-Json
```

A SIM slot `wwanSimSlotPresent = true` if a device with name matching `SIM|Nano-SIM|WWAN SIM` is found in either class.

---

## PCI Device Inspection

### Known WWAN Modem PCI/USB Vendor IDs

| Vendor | ID Type | Vendor ID | Notes |
|--------|---------|-----------|-------|
| Sierra Wireless | USB | `1199` | EM7455, EM7345, EM7430, EM7305 |
| Fibocom | USB | `2CB7` | L850-GL, FM350-GL, FM101-GL |
| Telit | USB | `1BC7` | LN940, LE910 |
| Qualcomm | USB | `05C6` | Qualcomm-based modems (including some Fibocom) |
| Huawei | USB | `12D1` | ME906s, ME906E |
| MediaTek (Ericsson heritage) | USB | `0BDB` | Ericsson H5321gw, N5321 |
| Ericsson Mobile Broadband | USB | `0BDB` | Older Lenovo models (T420, T430 era) |
| Dell Wireless | USB | `413C` | DW5821e (rebranded Fibocom/Sierra) |
| Quectel | USB | `2C7C` | EC20, EM12, EM160 |
| Longsung | USB | `1E0E` | Some budget WWAN cards |
| ZTE | USB | `19D2` | Some WWAN configurations |

### Extracting Vendor ID / Product ID from Win32_PnPEntity.DeviceID

DeviceID format for USB devices:
```
USB\VID_1199&PID_9091&REV_0006\XXXXXXXXXXXX
```

DeviceID format for PCI devices:
```
PCI\VEN_8086&DEV_7360&SUBSYS_00708086&REV_AA\XXXX
```

Go regex to extract from PnPEntity DeviceID:
```go
// USB
usbPattern := regexp.MustCompile(`(?i)USB\\VID_([0-9A-F]{4})&PID_([0-9A-F]{4})`)

// PCI
pciPattern := regexp.MustCompile(`(?i)PCI\\VEN_([0-9A-F]{4})&DEV_([0-9A-F]{4})`)
```

### PCI Class Code Filtering

PCI class codes useful for WWAN detection:
- `0702` — Simple Communication Controller (Modem)
- `0780` — Other Communication Controller
- `0200` — Ethernet Controller (some WWAN modems expose an Ethernet interface)

To get PCI class from Win32_PnPEntity, check `DeviceID` field for PCI prefix, then look up via:
```powershell
Get-WmiObject -Namespace root\CIMV2 -Class Win32_PnPEntity |
  Where-Object { $_.DeviceID -match '^PCI\\' } |
  Select-Object Name, DeviceID, ClassGuid |
  ConvertTo-Json
```

ClassGuid maps to class type. For modems: `{4d36e96d-e325-11ce-bfc1-08002be10318}`.

---

## USB Modem Detection Details

### USB Device Classes

USB devices relevant to WWAN detection:

| Class | Subclass | Protocol | Meaning |
|-------|----------|----------|---------|
| 0x02 | 0x02 | 0x01 | Abstract Control Model (ACM) — AT modem interface |
| 0x02 | 0x06 | 0x00 | Ethernet Networking — WWAN modems expose Ethernet interface |
| 0x02 | 0x0D | 0x00 | Mobile Broadband Interface Model (MBIM) — standard WWAN |
| 0xFF | any | any | Vendor-specific — many WWAN modems use this |

MBIM (0x0D) is the modern Windows standard for WWAN modems. If a device with USB class 0x0D is found, it is almost certainly a WWAN modem.

In practice, filtering by known vendor IDs is more reliable than USB class inspection in Go, because enumerating USB class data requires lower-level API calls.

---

## Registry Key Inspection

### Mobile Broadband Service Registration

```
HKLM\SYSTEM\CurrentControlSet\Services\wmbclass
```
If this key exists with non-null `ImagePath`, Windows Mobile Broadband Class Driver is loaded, indicating a WWAN device has been present (may persist even after card removal).

```
HKLM\SYSTEM\CurrentControlSet\Services\WwanSvc
```
WWAN service. Always present on Windows 8+. Check for active state:
```
HKLM\SYSTEM\CurrentControlSet\Services\WwanSvc\Enum
```
If `Count` > 0 under this Enum key, a WWAN device is registered.

### Network Interfaces Registry

```
HKLM\SYSTEM\CurrentControlSet\Control\Class\{4d36e972-e325-11ce-bfc1-08002be10318}
```
Iterate subkeys (0000, 0001, ...). Each subkey is a network adapter. Look for:
- `DriverDesc` containing WWAN keywords
- `*NdisDeviceType` = 1 (WWAN)
- `MediaType` or `*PhysicalMediaType` = 8 (WWAN)

Go PowerShell query:
```powershell
$adapters = Get-ItemProperty "HKLM:\SYSTEM\CurrentControlSet\Control\Class\{4d36e972-e325-11ce-bfc1-08002be10318}\*" -ErrorAction SilentlyContinue
$adapters | Where-Object { $_.'*PhysicalMediaType' -eq 8 -or $_.DriverDesc -match 'WWAN|LTE|Mobile' } |
  Select-Object DriverDesc, '*PhysicalMediaType' |
  ConvertTo-Json
```

`*PhysicalMediaType = 8` is the Windows NDIS constant for WWAN. This is a strong signal.

---

## Mobile Broadband API

### Windows.Networking.NetworkOperators

The `MobileBroadbandAccount` WinRT API provides the highest-fidelity WWAN detection. It confirms an active mobile broadband account and device.

**PowerShell approach (Windows 10/11):**
```powershell
try {
  $accounts = [Windows.Networking.NetworkOperators.MobileBroadbandAccount,
    Windows.Networking.NetworkOperators,
    ContentType=WindowsRuntime]::AvailableNetworkAccountIds
  $accounts | ConvertTo-Json
} catch {
  "NOT_AVAILABLE"
}
```

If this returns a non-empty list, WWAN is present and operational with a known provider.

Note: This API may not return results if no SIM is inserted even if the modem hardware is present.

---

## Lenovo-Specific Behavior

### Model Families Known to Support WWAN

Based on legacy `config.json` and `lenovo_psref_enriched.json` analysis, the following model series have WWAN options:
- ThinkPad T580 / T590 (type 20L9, 20N4/20N5)
- ThinkPad T490s (type 20NX, 20NY)
- ThinkPad T14s Gen 1 (type 20T0, 20T1)
- ThinkPad T15 Gen 1 (type 20S6, 20S7)
- ThinkPad T15 Gen 2 (type 20W4)
- ThinkPad P53s (type 20N6, 20N7)
- ThinkPad P15 Gen 1 (type 20ST, 20SU)
- ThinkPad P15s Gen 1 (type 20T4, 20T5)
- ThinkPad P15s Gen 2 (type 20W6, 20W7)
- ThinkPad X1 Carbon Gen 9 (type 20XW, 20XX)
- ThinkPad X390 Yoga (type 20NQ)
- ThinkPad L15 (type 20U3) — Nano-SIM slot listed

Note: ThinkBook 15 G2 ITL (`20VE`) does NOT have a WWAN/SIM slot in the legacy config.

### Known Lenovo WWAN Modem Part Numbers

| Part Number | Module | Notes |
|-------------|--------|-------|
| 01AX796 | Sierra Wireless EM7455 | Most common in T480/T580/X1C era |
| 01AX797 | Sierra Wireless EM7455 (Japan) | |
| 02DL829 | Fibocom L850-GL | Common in T490s/T14s era |
| 02DL830 | Fibocom L850-GL (variant) | |
| 04X6034 | Sierra Wireless EM7345 | Older T440/T450 era |
| 5W10V25854 | Fibocom FM350-GL | Newer Gen 3/4 models |
| 5W10V25855 | Fibocom FM350-GL (variant) | |
| 5W10W39794 | Fibocom FM101-GL (5G) | ThinkPad Gen 3+ 5G models |

These part numbers may appear in the device description or driver info from `Win32_PnPSignedDriver`.

### Empty M.2 WWAN Slot vs Populated Slot

Detecting an empty M.2 WWAN slot (slot present, modem absent) is generally not possible purely via software. The M.2 slot has no power to enumerate when empty.

Indicators that suggest a slot exists but is empty:
1. `metadata.wwanCapableChassisKnown = true` (from PSREF config)
2. No modem found in `Win32_PnPEntity` after full sweep
3. `WwanSvc` registry key shows `Count = 0`

In this case: report `wwanModemDetected = false`, `wwanConfidence = "absent"`, and include a note that the chassis supports WWAN but no card was found.

### BIOS/UEFI WWAN Feature Flags

Lenovo BIOS exposes some features via WMI. Check the `root\WMI` namespace:

```powershell
Get-WmiObject -Namespace root\WMI -List | Where-Object { $_.Name -match 'Lenovo' } |
  Select-Object Name
```

Look for `LENOVO_MOBILE_BROADBAND_STATUS` or similar. This is model-dependent and undocumented. Check may fail silently — treat as optional.

```powershell
try {
  $mbb = Get-WmiObject -Namespace root\WMI -Class LENOVO_MOBILE_BROADBAND_STATUS -ErrorAction Stop
  $mbb | ConvertTo-Json
} catch {
  "NOT_AVAILABLE"
}
```

### Lenovo ACPI Device Naming Conventions

Lenovo ACPI devices sometimes appear in Device Manager under the "System" category. Look for:
- Devices with description `"ERICSSON wireless modem"` — older models
- `"Qualcomm 9x07 SnapdragonX5 LTE"` — Qualcomm-based WWAN
- Devices under Modem class (ClassGuid `{4d36e96d-e325-11ce-bfc1-08002be10318}`)

---

## Confidence Level Definitions

### "confirmed"
All of the following are true:
- Device found in `Win32_PnPEntity` with WWAN-pattern name/description
- AND device found in `Get-NetAdapter` as an active network adapter (OR `netsh mbn show interfaces` returns > 0 interfaces)
- AND `Win32_PnPEntity.Status` = `"OK"` (device is operational)
- AND vendor ID matches the known WWAN vendor list

### "likely"
Any one of the following is true:
- Device found in `Win32_PnPEntity` with WWAN-pattern name, vendor ID matches known list, but `Get-NetAdapter` shows no corresponding adapter (driver issue or radio off)
- OR `netsh mbn show interfaces` returns > 0 but `Win32_PnPEntity` check inconclusive
- OR `*PhysicalMediaType = 8` found in registry but no active adapter
- OR device found in `Win32_PnPEntity` with WWAN ClassGuid but non-matching name pattern

### "possible"
Any one of the following is true:
- Device found with WWAN-suggesting name but in a disabled state (`Status = "UNKNOWN"` or `ConfigManagerErrorCode != 0`) — device present but driver issue
- OR modem found in `Win32_PnPEntity` but `Status = "Error"` — card inserted but not functional
- OR a smart card reader with SIM-related name found but no network adapter (slot may have SIM but modem uncertain)
- OR BIOS WMI query suggests WWAN capability but no PnP device found

### "unknown"
All of the following are true:
- No WWAN device found via any method
- No metadata available to determine chassis capability (`wwanCapableChassisKnown = null`)
- Detection was either not attempted (legacy import) or all methods returned no results with no basis to conclude absent

Use `"unknown"` for legacy-migrated data where detection was never run.

### "absent"
All of the following are true:
- No WWAN device found via any method (PnPEntity, NetworkAdapter, GetNetAdapter, netsh mbn, registry)
- High confidence that the sweep was complete (no errors, machine is running normally)
- Either: metadata says chassis is not WWAN-capable (`wwanCapableChassisKnown = false` or null)
- OR: all detection methods ran cleanly with zero results

Use `"absent"` (not `"unknown"`) when detection was run and genuinely found nothing.

---

## False Positive Risks

### Bluetooth Devices
Bluetooth adapters share ClassGuid `{4d36e972-e325-11ce-bfc1-08002be10318}` with network adapters. Ensure name/description filter excludes `Bluetooth` explicitly before any WWAN keyword matching.

### GPS Modules
Some Lenovo models (notably some P-series and X1-series) have a GNSS/GPS module that appears in PnP as a communication device. Filter:
- Exclude names matching `GPS`, `GNSS`, `Location`, `Global Navigation`
- Exclude ClassGuid `{09343630-af2f-11d2-81c8-00a0c91405dd}` (Sensor class)

### Intel Integrated Cellular
Intel Tiger Lake and later processors include an embedded LTE/5G modem in some SKUs. This is NOT a WWAN card but an Intel integrated function. Filter:
- `"Intel(R) XMM 7360 LTE Advanced"` — integrated, not a separate card
- Look for `SUBSYS` in PCI DeviceID containing Intel vendor ID (`8086`) for the subsystem — if both vendor and subsystem are Intel, likely integrated

However: for eBay listing purposes, even an integrated modem counts as WWAN capability. Handle carefully.

### Virtual and Emulated Adapters
Virtual adapters from VPN software, VMware, Hyper-V may have names that contain cellular network operator names (some VPN naming). Filter:
- Exclude `Virtual`, `TAP`, `VMware`, `Hyper-V`, `VirtualBox`, `Loopback`, `Tunnel`

### USB Tethering
A phone tethered via USB may appear as `Remote NDIS` or `USB Ethernet/RNDIS Gadget`. This is NOT a WWAN modem. Filter:
- Exclude `RNDIS`, `Remote NDIS`, `Gadget`

---

## False Negative Risks

### BIOS-Disabled WWAN
If WWAN is disabled in Lenovo BIOS (`Security` → `I/O Port Access` → `Wireless WAN` = Disabled), the modem does not appear in Device Manager at all. The detection sweep returns zero results even though the card is physically present.

Mitigation: If `wwanCapableChassisKnown = true` and no WWAN found, set confidence `"absent"` but add a note that BIOS-disabled WWAN cannot be detected. The operator should check BIOS if WWAN is expected.

### Driver Not Installed
If a WWAN card is present but Windows never received a driver (no internet during OOBE, or driver removed), the card appears in `Win32_PnPEntity` as an "Unknown device" (no descriptive name) but will be recognized if the DeviceID vendor ID is checked.

Mitigation: Always check USB/PCI vendor IDs even for unknown-named devices. An unknown device with VID `1199` (Sierra Wireless) should be flagged as `"likely"`.

### WWAN Radio Off
The Windows radio management (`msRadio`) can disable the WWAN adapter while leaving it in PnP. `Get-NetAdapter` may show the adapter as `Disabled`. The card is present but `Status` may not be `"OK"`.

Mitigation: Report the device as `"likely"` even if status is not `"OK"` as long as the vendor ID matches.

### Device Present, No SIM, No Signal
A WWAN card without a SIM and in a location with no signal still appears in PnP and can be detected. `netsh mbn show interfaces` may still report 0 registered providers. This is fine — the card is still `"confirmed"` if found via PnPEntity + correct vendor ID.

---

## Edge Cases

### BIOS-Disabled Modem (Cannot Detect)
See False Negative Risks above. The only mitigation is:
1. Check PSREF metadata
2. Add a note to the operator: "WWAN capability reported by PSREF but not detected. Verify BIOS settings."

### Multiple WWAN Adapters
Unlikely but possible (e.g. Sierra Wireless modem + separate GPS with modem-like descriptor). Handled by `wwanDevices[]` being an array. Report all detected devices. Set overall `wwanConfidence` based on highest-confidence device.

### SIM Present, No Signal
`wwanSimInserted = true` if the Mobile Broadband API returns a non-null SIM. Signal quality is irrelevant for detection purposes.

### Card Present with Corrupted Driver
`Win32_PnPEntity.Status = "Unknown"` or `ConfigManagerErrorCode` not 0. Set `wwanConfidence = "possible"`. Note the error code.

---

## Detection Algorithm (Pseudocode)

```
function DetectWWAN(metadata: ModelMetadata) -> WWANResult:

  result = WWANResult{
    wwanCapableChassisKnown: metadata.wwanCapableChassisKnown,
    wwanDevices: [],
    wwanConfidence: "unknown"
  }

  // Step 1: PnP Entity sweep (most important)
  pnpDevices = RunPowerShell(WIN32_PNP_QUERY)
  for each device in pnpDevices:
    if matchesWWANExclusions(device.Name):  // Bluetooth, GPS, Virtual
      continue
    if matchesWWANPatterns(device.Name, device.Description):
      wwanDevice = parseWWANDevice(device)
      result.wwanDevices.append(wwanDevice)
    elif extractVendorID(device.DeviceID) in KNOWN_WWAN_VENDOR_IDS:
      wwanDevice = parseWWANDevice(device)
      wwanDevice.confidenceLevel = "likely"  // Known vendor, non-obvious name
      result.wwanDevices.append(wwanDevice)

  // Step 2: Get-NetAdapter cross-reference
  netAdapters = RunPowerShell(GET_NET_ADAPTER_QUERY)
  for each adapter in netAdapters:
    if adapter.MediaType == "WWAN" or matchesWWANPatterns(adapter.InterfaceDescription):
      // Try to correlate with Step 1 result
      matched = correlate(adapter, result.wwanDevices)
      if matched:
        matched.confidenceLevel = "confirmed"
        matched.detectionMethod += "+GetNetAdapter"
      else:
        // New device found only in NetAdapter
        result.wwanDevices.append(newWWANDeviceFromAdapter(adapter, "likely"))

  // Step 3: netsh mbn
  mbnResult = RunCommand("netsh mbn show interfaces")
  if mbnInterfaceCount(mbnResult) > 0:
    if result.wwanDevices is empty:
      result.wwanDevices.append(syntheticWWANDeviceFromNetsh(mbnResult, "likely"))
    else:
      for device in result.wwanDevices:
        if device.confidenceLevel == "likely":
          device.confidenceLevel = "confirmed"  // netsh confirms it
          device.detectionMethod += "+netsh-mbn"

  // Step 4: Registry check (supplemental)
  wwanSvcCount = ReadRegistry("HKLM\SYSTEM\CurrentControlSet\Services\WwanSvc\Enum\Count")
  if wwanSvcCount > 0 and result.wwanDevices is empty:
    result.wwanDevices.append(syntheticWWANDevice("registry", "possible"))

  // Step 5: SIM slot detection
  simDevices = RunPowerShell(WIN32_SMART_CARD_READER_QUERY)
  result.wwanSimSlotPresent = any(d.Name matches "SIM" for d in simDevices)

  // Step 6: Determine modem detected
  result.wwanModemDetected = len(result.wwanDevices) > 0

  // Step 7: Determine SIM inserted (requires modem + mobile broadband API)
  if result.wwanModemDetected:
    simStatus = RunPowerShell(MOBILE_BROADBAND_ACCOUNT_QUERY)
    result.wwanSimInserted = simStatus.HasActiveSIM

  // Step 8: Determine overall confidence
  if len(result.wwanDevices) == 0:
    result.wwanConfidence = "absent"
  else:
    bestConfidence = max(d.confidenceLevel for d in result.wwanDevices)
    result.wwanConfidence = bestConfidence

  // Step 9: Build notes
  if result.wwanModemDetected:
    result.wwanNotes = buildDetectedNote(result.wwanDevices)
  elif result.wwanCapableChassisKnown == true:
    result.wwanNotes = "PSREF confirms chassis supports WWAN, but no modem detected. " +
                       "Unit may have shipped without WWAN card. " +
                       "If WWAN expected, check BIOS settings (Security > I/O Port Access > Wireless WAN)."
  else:
    result.wwanNotes = "No WWAN hardware detected."

  return result
```

---

## Go Implementation Notes

### Invoking PowerShell from Go

```go
import (
    "bytes"
    "encoding/json"
    "os/exec"
)

func runPowerShell(script string) ([]byte, error) {
    cmd := exec.Command(
        "powershell.exe",
        "-NonInteractive",
        "-NoProfile",
        "-ExecutionPolicy", "Bypass",
        "-Command", script,
    )
    var stdout, stderr bytes.Buffer
    cmd.Stdout = &stdout
    cmd.Stderr = &stderr
    err := cmd.Run()
    if err != nil {
        // Non-zero exit is common for queries that return no results
        // Return stderr for diagnostics but don't always treat as error
        return nil, fmt.Errorf("powershell: %w: %s", err, stderr.String())
    }
    return stdout.Bytes(), nil
}
```

### Parsing WMI JSON Output

Use `ConvertTo-Json -Depth 3` on the PowerShell side to get structured JSON. Always add `-ErrorAction SilentlyContinue` to avoid aborting when some properties are inaccessible.

Full WMI PnP query for Go invocation:
```go
const pnpWWANQuery = `
Get-WmiObject -Class Win32_PnPEntity -ErrorAction SilentlyContinue |
Where-Object {
    ($_.Name -match 'WWAN|LTE|LTE-A|Mobile Broadband|Wireless WAN|Cellular|Sierra Wireless|Fibocom|Ericsson|EM7455|EM7345|L850|FM350' -or
     $_.Description -match 'WWAN|LTE|Mobile Broadband|Wireless WAN') -and
    $_.Name -notmatch 'Bluetooth|Wi-Fi|Wireless LAN|GPS|GNSS|Location|Virtual|VMware|TAP'
} |
Select-Object Name, Description, DeviceID, ClassGuid, Status, ConfigManagerErrorCode |
ConvertTo-Json -Depth 2
`
```

### Parsing DeviceID for Vendor/Product ID

```go
import "regexp"

var (
    usbVIDPID = regexp.MustCompile(`(?i)USB\\VID_([0-9A-F]{4})&PID_([0-9A-F]{4})`)
    pciVENDEV = regexp.MustCompile(`(?i)PCI\\VEN_([0-9A-F]{4})&DEV_([0-9A-F]{4})`)
)

func extractUSBIDs(deviceID string) (vendorID, productID string) {
    m := usbVIDPID.FindStringSubmatch(deviceID)
    if len(m) == 3 {
        return strings.ToLower(m[1]), strings.ToLower(m[2])
    }
    return "", ""
}
```

### Recommended Package Structure for WWAN

```
internal/
  capture/
    wwan/
      wwan.go           -- WWANResult type, Detect() entry point
      pnp.go            -- Win32_PnPEntity queries
      netadapter.go     -- Win32_NetworkAdapter + Get-NetAdapter queries
      netsh.go          -- netsh mbn parser
      registry.go       -- Registry key inspection
      simslot.go        -- SIM slot detection (SmartCardReader)
      mbapi.go          -- Mobile Broadband API wrapper
      vendors.go        -- Known vendor ID map + name patterns
      confidence.go     -- Confidence level calculation
      wwan_test.go      -- Unit tests with mock PnP device lists
```

### Testing Approach

WWAN detection tests should use mock PowerShell output (prerecorded JSON strings) injected via an interface:

```go
type PowerShellRunner interface {
    Run(script string) ([]byte, error)
}

type MockRunner struct {
    Responses map[string][]byte
}

func TestWWANConfirmed(t *testing.T) {
    runner := &MockRunner{
        Responses: map[string][]byte{
            "Win32_PnPEntity": []byte(sierraWirelessPnPJSON),
            "Get-NetAdapter":  []byte(wanAdapterJSON),
        },
    }
    result := DetectWWAN(runner, mockMetadata)
    assert.Equal(t, "confirmed", result.wwanConfidence)
    assert.True(t, result.wwanModemDetected)
    assert.Equal(t, "1199", result.wwanDevices[0].vendorId)
}
```

Key test cases required:
1. Sierra Wireless EM7455 — confirmed via PnPEntity + GetNetAdapter
2. Fibocom L850-GL — confirmed via PnPEntity only (driver present, no network adapter)
3. Unknown device with VID `1199` — classified as "likely"
4. BIOS-disabled modem — device in PnP with error code, classified as "possible"
5. No devices found, chassis known WWAN-capable — classified as "absent" with note
6. No devices found, no metadata — classified as "unknown"
7. GPS module present (should NOT be classified as WWAN)
8. Bluetooth adapter present (should NOT be classified as WWAN)
9. Legacy-imported data — WWAN confidence = "unknown", no detection run
10. Multiple adapters — highest confidence wins for overall; all devices reported in array
