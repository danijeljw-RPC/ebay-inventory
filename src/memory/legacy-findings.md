# Legacy Findings

Phase 1 Discovery — completed 2026-05-28.

---

## Repository Layout

Each of the three legacy tools lives in its own subdirectory under `./legacy/` and each is an independent Git repo (has its own `.git/`):

```
legacy/PcDumpTool/          C# .NET 10, Windows-only capture tool
legacy/PcInventoryTool/     C# .NET 10, early identity-only prototype
legacy/eBayListingGenerator/ C# .NET 10, parse-TXT-to-JSON + JSON-to-HTML pipeline
```

---

## 1. PcDumpTool

### Purpose
Capture machine hardware data on Windows and write structured JSON.
Push/pull `config.json` to/from a GitHub repository.

### File inventory
```
Program.cs                       Entry point + DI wiring
Cli/CommandLineTokenizer.cs      Tokenises argv into ParsedCommand
Cli/CommandRouter.cs             Routes to ICommandHandler by name
Commands/CaptureCommand.cs       Main capture + enrich + write-JSON
Commands/HelpCommand.cs          Prints help
Commands/PullConfigCommand.cs    Download config.json from GitHub
Commands/PushJsonCommand.cs      Upload a JSON file to GitHub
Commands/ShowModelCommand.cs     (empty — file exists but 1-byte)
Commands/ValidateConfigCommand.cs (empty)
Abstractions/ICommand.cs         Interface
Abstractions/ICommandContext.cs  Context bag
Abstractions/ICommandHandler.cs  Handler interface
Abstractions/IConfigRepository.cs
Abstractions/IGitHubRepositoryClient.cs
Abstractions/IPlatformCaptureService.cs
Services/Config/JsonConfigRepository.cs
Services/GitHub/GitHubRepositoryClient.cs  GitHub API upload/download
Services/Output/JsonFileWriter.cs
Services/Platform/WindowsCaptureService.cs  WMI-based capture
Services/Platform/MacOsCaptureService.cs    NotSupportedException stub
Services/Platform/LinuxCaptureService.cs    NotSupportedException stub
Services/Platform/PlatformCaptureDispatcher.cs  OS-dispatch
Support/AdminGuard.cs            WindowsPrincipal admin check
Support/DefaultPorts.cs          (empty — 1-byte file)
Support/OutputEnricher.cs        Applies ModelConfig to OutputRoot
Support/ProcessRunner.cs         (not yet read — likely shell runner)
Models/AppConfig.cs              (empty — 1-byte file)
Models/ModelCOnfig.cs            (note: typo in filename — 1-byte file)
Models/PortDefinition.cs         (empty — 1-byte file)
Models/Output/OutputRoot.cs      (empty — root model only 1-byte file)
```

**Note: several model files are empty stubs (1 byte). The project compiles based on the real content in `Services/Platform/WindowsCaptureService.cs` and `Support/OutputEnricher.cs`.**

### Commands
- `capture` — requires Windows + Administrator; reads config.json; calls `PlatformCaptureService.CaptureAsync()`; enriches with ModelConfig; writes `{serial}.json`
- `pull-config` — downloads `config.json` from GitHub using `GITHUB_TOKEN`
- `push-json` — uploads a JSON file to GitHub
- `show-model` — stub (empty)
- `validate-config` — stub (empty)

### Hardware capture (WindowsCaptureService.cs)
Uses `System.Management` (WMI):

| Field | WMI Query |
|-------|-----------|
| Manufacturer | `Win32_ComputerSystem.Manufacturer` |
| Model | `Win32_ComputerSystem.Model` |
| ModelCode | `Win32_BaseBoard.Product` |
| Serial | `Win32_BIOS.SerialNumber` |
| CPU name, cores, threads, max MHz | `Win32_Processor` |
| RAM | (stub placeholder comment) |
| Storage | (stub placeholder comment) |
| GPU | (stub placeholder comment) |
| Windows | (stub + registry comment) |
| WinSAT scores | `Win32_WinSAT` — CPU/D3D/Disk/Graphics/Memory/WinSPR scores |

**Important gap**: RAM, Storage, GPU, and Windows capture are stubbed out in `WindowsCaptureService.cs`. Only CPU identity and WinSAT are fully implemented in this codebase.

### GitHub integration
- `GitHubRepositoryClient` implements `IGitHubRepositoryClient`
- `DownloadFileAsync(owner, repo, path, branch, token, outputPath, ct)` — raw content download
- `UploadFileAsync(owner, repo, path, branch, token, message, bytes, ct)` — API file upload
- Token from CLI arg `token=...` or env `GITHUB_TOKEN`

### Config format (shared with eBayListingGenerator)
`config.json` is a dictionary keyed by full model serial/code (e.g. `"20L9001MUS"`):
```json
{
  "20L9001MUS": {
    "manufacturer": "Lenovo",
    "modelGenericName": "T580 ThinkPad (type 20L9, 20LA)",
    "ports": [...],
    "yearOfRelease": 2018,
    "dimensions": { "widthCm": 36.58, ... },
    "weight": { "kg": 1.95, "lbs": 4.29, "notes": "..." },
    "screenBrightnessNits": "220 / 250 / 300"
  }
}
```

### OutputEnricher
`OutputEnricher.ApplyModelReference(output, modelConfig)` copies:
- manufacturer, modelGenericName, yearOfRelease
- hasTouchScreenPotential
- dimensions (weight, height, width, depth in cm)
- mobileData (hasSimSlotPotential, hasWwanPotential, notes)
- ports (enabled ports from config, or `DefaultPorts.AllDisabled()`)

### NuGet dependencies
- `System.Management` v9.0.0 (Windows only conditional reference)

---

## 2. PcInventoryTool

### Purpose
Earliest prototype — just captures and displays device identity.

### File inventory
```
Program.cs                         4-line main: read and print identity
Models/DeviceIdentity.cs           record with Manufacturer/Model/ModelCode/SerialNumber
Services/DeviceIdentityReader.cs   WMI-based identity reader
schemas/pcspecconfig.schema.json   JSON Schema draft 2020-12 for full spec document
```

### Hardware capture
Uses `System.Management` (WMI) to query:
- `Win32_ComputerSystem` — Manufacturer, Model, **SystemSKUNumber** (primary ModelCode source)
- `Win32_ComputerSystemProduct` — IdentifyingNumber, Version, Name (fallback ModelCode)
- `Win32_BIOS` — SerialNumber

**Key insight**: `SystemSKUNumber` from `Win32_ComputerSystem` is the cleanest way to get the Lenovo model code (e.g. `20L9001MUS`). PcInventoryTool implements this correctly while PcDumpTool uses `Win32_BaseBoard.Product` instead.

### Normalization rules
```csharp
"System Product Name" => null,
"To Be Filled By O.E.M." => null,
"Default string" => null,
```
These strings from WMI should be treated as absent.

### JSON Schema (pcspecconfig.schema.json)
Full draft-2020-12 schema for the unified data model. See `data-model.md` for the full breakdown.

### NuGet dependencies
- `System.Management` v10.0.3 (unconditional — likely a bug; should be Windows-conditional)

---

## 3. eBayListingGenerator

### Purpose
Parse TXT files (produced by an earlier capture process) into structured JSON listing files, then render those JSON files to eBay-compatible HTML.

### File inventory
```
Program.cs                       Entry point, routes "extract" and "render"
Services/ExtractCommand.cs       Reads 3 TXT files; builds listing JSON
Services/RenderCommand.cs        Reads listing JSON; renders HTML template
Services/ListingBuilder.cs       Constructs ListingRoot from parsed data
Services/HeadlineBuilder.cs      Builds eBay title + subtitle strings
Services/GradeCalculator.cs      Derives overall condition grade from parts
Services/GpuExtractor.cs         Extracts GPU info from full+normalized TXT
Services/ModelCatalog.cs         Loads and resolves model from config.json
Services/PortCatalog.cs          Default port catalogue (all disabled)
Parsing/CompactParser.cs         Parses compact TXT (key: value lines)
Parsing/FullParser.cs            Parses full/detailed TXT (INI + regex)
Parsing/NormalizedParser.cs      Parses normalized TXT (key: value lines)
Parsing/IniFile.cs               INI-style section parser used by FullParser
Rendering/HtmlRenderer.cs        Main rendering engine (section builders)
Rendering/HtmlTemplateEngine.cs  {{TOKEN}} substitution engine
Rendering/HtmlFragments.cs       HTML helper utilities
Rendering/ListingRenderer.cs     Alternative renderer using ListingDocument model
Grading/ConditionGrader.cs       Resolves condition option IDs to grade+text
Grading/Grade.cs                 Grade enum (Excellent=0 through ForParts=4)
Grading/GradePalette.cs          Color palettes per grade
Models/ListingRoot.cs            Primary data model for extract/render pipeline
Models/ListingDocument.cs        Alternative data model used by ListingRenderer
Models/Identity.cs               manufacturer/model/modelCode/serial
Models/Headline.cs               title/subtitle
Models/Specs.cs                  cpu/ram/gpus/storage/display/wifi aggregate
Models/CpuInfo.cs                name/cores/threads/maxClockMHz
Models/RamInfo.cs                totalGiB/readableGB/moduleCount/modules[]
Models/StorageInfo.cs            primary disk + system drive
Models/DisplayInfo.cs            sizeInches/maxResolution/refreshHz
Models/WifiInfo.cs               generation/radios[]/driverVendor/driverVersion
Models/GpuInfo.cs                name/vendor/driverVersion/vramGiB
Models/BatteryInfo.cs            designCapacitymWh/fullChargeCapacitymWh/healthPct/cycleCount
Models/WindowsInfo.cs            product/displayVersion/version/build/ubr/installedUtc
Models/Condition.cs              forPartsNotWorking/grade/note/parts{}
Models/ConditionGrade.cs         ConditionGrade enum
Models/ConditionOptionsCatalog.cs Extensive catalog of per-part condition options
Models/ModelReference.cs         hasTouchScreenPotential + MobileDataRef
Models/PortOption.cs             enabled/name/count/notes
Models/SimpleItems.cs            items[] list wrapper
Models/GradeStyle.cs             CSS class mapping for grade
Models/ModelInfo.cs              Manufacturer + ModelGenericName (from config.json)
Utils/Argv.cs                    CLI argument parser
Utils/EmbeddedTemplate.cs        (not fully read — template loading helper)
Utils/Format.cs                  GiBToHuman() helper
Utils/Html.cs                    HTML escape helper
Utils/HelpText.cs                Usage text
Utils/JsonDefaults.cs            JSON serializer options
Templates/default.html           The eBay listing HTML template
config.json                      Local model metadata database
lenovo_psref_enriched.json       PSREF-enriched version of config.json
run-all.zsh                      Build + extract + render all (dotnet run)
run-json.zsh                     Extract only (osx-arm64 published binary)
run-html.zsh                     Render only (osx-arm64 published binary) + fix-ups
convert-heic2jpg.zsh             Batch convert HEIC photos to JPG via ImageMagick
README.md                        Single-line: HEIC to JPG ImageMagick command
```

### Workflow
```
INST/INST/*.txt (serial.txt, serial_compact.txt, serial_normalized.txt)
    |
    v
extract command
    |-- NormalizedParser   (key: value lines from serial_normalized.txt)
    |-- FullParser         (INI sections + regex from serial.txt)
    |-- CompactParser      (simple key: value from serial_compact.txt)
    |-- GpuExtractor       (GPU from full INI [GPU.N] sections)
    |-- ModelCatalog       (lookup manufacturer + generic name from config.json)
    |-- HeadlineBuilder    (eBay title + subtitle string)
    v
serial.listing.json
    |
    v
render command
    |-- GradeCalculator    (derives overall grade from condition.parts)
    |-- HtmlRenderer       (builds each section as HTML fragments)
    |-- Template default.html  ({{TOKEN}} substitution)
    v
serial.html (eBay-ready HTML)
```

### Input TXT file structure
The tool expects three files per machine:
1. `{serial}.txt` — full/verbose output with INI sections: `[Windows]`, `[CPU]`, `[CPU.N]`, `[RAM]`, `[RAM.Module.N]`, `[Disk.Physical.0]`, `[Disk.SystemDrive]`, `[GPU]`, `[GPU.N]`
2. `{serial}_compact.txt` — one-liner key: value, e.g. `CPU: Intel Core i7-10510U`, `RAM: 16 GB`
3. `{serial}_normalized.txt` — flat key: value without section headers

These TXT files are produced by a separate (not present in this repo) capture process — likely the older PcDumpTool or a PowerShell script.

### run-html.zsh post-processing — important bug/quirk
```zsh
find "$HTML_DIR" -type f -name "*.html" -exec gsed -i 's/&amp;bull;/\&bull;/g' {} +
find "$HTML_DIR" -type f -name "*.html" -exec gsed -i 's/VeryGood/Very Good/g' {} +
```
The `&bull;` issue means the subtitle was double-encoding HTML entities. The `VeryGood` fix means the condition grade was rendering without a space. Both are bugs in the C# code that were patched by shell post-processing.

### Shell scripts
- `run-all.zsh` — uses `dotnet run`; loops `INST/INST/*.txt` skipping files with `_` in name
- `run-json.zsh` — uses `./publish/osx-arm64/eBayListingGenerator` binary (macOS arm64)
- `run-html.zsh` — same binary + two gsed fixups
- `convert-heic2jpg.zsh` — `magick "$f" -auto-orient -colorspace sRGB -quality 92 -strip`

**External dependency**: ImageMagick (`magick` command) for photo conversion.

### config.json vs lenovo_psref_enriched.json
Two nearly identical files. `lenovo_psref_enriched.json` is a cleaner version of `config.json`:
- More complete dimension/weight data
- Slightly different port descriptions
- Missing the `MODEL_ID_HERE` placeholder template entry

Both files contain the same 12 Lenovo model entries:
- 20S6S0WU00 (T15 Gen 1)
- 20U30014AU (L15)
- 20N5S2M600 (T590)
- 20XWS01X00 / 20XW001CAU (X1 Carbon Gen 9, two entries for same model family)
- 20W4007DAU (T15 Gen 2)
- 20NQS05A00 (X390 Yoga)
- 20N6S01X00 (P53s)
- 20STS0RA00 (P15 Gen 1)
- 20W6004PAU (P15s Gen 2)
- 20NXS03L00 / 20NXS00U00 (T490s, two entries for same model)
- 20VE (ThinkBook 15 G2 ITL)
- 20L9001MUS (T580 — the example from CLAUDE.md)
- 20T40027AU (P15s Gen 1)
- 20T0003FAU (T14s Gen 1)
- 20R3001YAU (L13)

### Business rules preserved in eBayListingGenerator

**Storage size normalisation** (GiB to marketed GB):
```csharp
sg >= 230 && sg <= 245 -> 256
sg >= 450 && sg <= 490 -> 512
sg >= 900 && sg <= 990 -> 1024
sg >= 1800 && sg <= 1980 -> 2048
```

**CPU display name cleanup**:
- Remove `Intel(R) ` prefix
- Replace `Core(TM) ` with `Core `
- Remove `CPU` suffix
- Collapse double spaces

**Windows display name shortening**:
- `Windows 10 Pro` -> `Win10 Pro`
- `Windows 11 Home` -> `Win11 Home`

**eBay title format**:
```
{Manufacturer} {ModelGenericName} (Model {modelId}) - {cpu} / {ram} / {storage} / {win}
```
Example:
```
Lenovo T580 ThinkPad (type 20L9, 20LA) (Model 20L9001MUS) - Core i7-8550U / 16GB RAM / 512GB HDD / Win10 Pro
```

**Note**: the title uses `HDD` hardcoded even for SSDs — this is a bug in `HeadlineBuilder.BuildTitle()`.

**Condition grade logic**:
- Overall grade = worst part grade (lid, back, sides, keyboard, trackpad, screen)
- `forPartsNotWorking: true` overrides everything to `ForParts`
- Grade scoring: Excellent=5, VeryGood=4, Good=3, Fair=2, ForParts=1

**WWAN/Mobile Data section** only renders if `modelReference.mobileData.hasSimSlotPotential || hasWwanPotential` is true. When shown, the disclaimer reads:
> WWAN / SIM support is model-dependent and may require antennas, tray, and card not fitted to this unit.

**Default included items**:
```
"Laptop only"
"Generic 65W USB-C AU Power adapter / charger"
```

**Default notes**:
```
"Windows is activated using an OEM license. Changes to Windows activation status depends on your Microsoft account / licensing and is not guaranteed."
"Photos form part of the description."
```

**Shipping wording** (hardcoded in template):
- Free Parcel Post (Australia Post)
- $10 flat fee Express Post (Australia Post)
- Local pickup available (Newtown, NSW)

**Note**: `run-html.zsh` shows `$23` for Express Post; the template says `$10`. Inconsistency.

### Known bugs
1. `HeadlineBuilder` uses `HDD` hardcoded for storage type regardless of NVMe/SATA
2. `&bull;` double-encoding — worked around in shell post-processing
3. `VeryGood` rendered without space — worked around in shell post-processing
4. `ModelCatalog.ResolveOrFail()` calls `Environment.Exit(1)` on missing model, which is not test-friendly
5. `PcInventoryTool.csproj` has `System.Management` listed twice (both conditional and unconditional)
6. config.json and lenovo_psref_enriched.json are partially duplicated and inconsistent in some field values
7. No WWAN hardware detection — WWAN is only indicated via static config.json metadata, not by actually detecting hardware

---

## External Dependencies

| Dependency | Used by | Purpose |
|------------|---------|---------|
| System.Management (NuGet) | PcDumpTool, PcInventoryTool | WMI queries on Windows |
| GitHub REST API | PcDumpTool | config.json sync |
| GITHUB_TOKEN env var | PcDumpTool | Auth for GitHub API |
| ImageMagick (`magick` CLI) | eBayListingGenerator scripts | HEIC-to-JPG photo conversion |
| `gsed` (GNU sed on macOS) | eBayListingGenerator scripts | HTML post-processing fixups |
| Australia Post logo (Wikimedia) | default.html template | Shipping section image |

---

## Workflows Summary

### Full listing generation workflow (eBayListingGenerator)
1. Operator captures machine data → produces three `.txt` files (capture tool not in this repo)
2. Place TXT files in `./INST/INST/` folder
3. Run `run-all.zsh` (or `run-json.zsh` + `run-html.zsh`)
4. Edit `config.json` to ensure machine model is present
5. Edit generated `.listing.json` to enable correct ports, set condition grades
6. Re-run render step to produce final HTML
7. Copy HTML into eBay listing

### Config sync workflow (PcDumpTool)
1. `inventory pull-config --repo owner/repo --token ...` — downloads config.json from GitHub
2. Make changes locally
3. `inventory push-json --repo owner/repo --input config.json --path config.json` — uploads back

---

## Notable Observations

- There are TWO distinct data models: `ListingRoot` (used by extract/render pipeline in EbayListingGenerator namespace) and `ListingDocument` (used by the newer `ListingRenderer` / `ConditionGrader` classes in `eBayListingGenerator` namespace — note case difference). These coexist in the same project, suggesting an in-progress refactor was started but not completed.
- The `ListingDocument.ModelReference.Ports` is `List<string>` (plain text port names) vs `ListingRoot.Ports` which is `List<PortOption>` (structured with enabled/count/notes). The newer model is richer.
- `ConditionOptionsCatalog` is defined in the newer `eBayListingGenerator` namespace (lowercase prefix) but it is not used by the main `EbayListingGenerator.Services.RenderCommand`. It appears to be newer code not yet wired in.
- The three TXT files required by `eBayListingGenerator` are produced by an undocumented external process — this is the biggest gap in the current workflow.
