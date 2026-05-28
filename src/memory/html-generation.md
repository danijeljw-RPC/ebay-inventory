# HTML Generation

Phase 1 Discovery — completed 2026-05-28.

---

## Template Overview

File: `legacy/eBayListingGenerator/Templates/default.html`

The template is a self-contained HTML fragment (not a full `<html>` document). eBay hosts listing descriptions as HTML fragments, not full pages, so no `<html>`, `<head>`, or `<body>` tags are used.

### Template Structure

```
<div> (outer wrapper — font-family, font-size, color)
  <div> (inner card — border, border-radius, padding, white background)

    <!-- TITLE block -->
    {{TITLE}}

    <!-- SUBTITLE block -->
    {{SUBTITLE}}

    <!-- Dynamic sections (each renders to empty string if data missing) -->
    {{SECTION_QUICK_HIGHLIGHTS}}
    {{SECTION_SPECS_THIS_UNIT}}
    {{SECTION_WIFI}}
    {{SECTION_DISPLAY}}
    {{SECTION_BATTERY}}
    {{SECTION_MOBILE_DATA}}
    {{SECTION_PORTS}}
    {{SECTION_INCLUDED}}
    {{SECTION_NOTES}}
    {{SECTION_CONDITION}}

    <!-- Static shipping section (hardcoded in template) -->
    <!-- Static condition guide section (hardcoded in template) -->

  </div>
</div>
```

### Token List

| Token | Rendered by | Condition |
|-------|-------------|-----------|
| `{{TITLE}}` | `HtmlRenderer.Render()` | Always |
| `{{SUBTITLE}}` | `HtmlRenderer.Render()` | Always |
| `{{SECTION_QUICK_HIGHLIGHTS}}` | `BuildQuickHighlights()` | Omitted if fewer than 2 items |
| `{{SECTION_SPECS_THIS_UNIT}}` | `BuildSpecsThisUnit()` | Omitted if all empty |
| `{{SECTION_WIFI}}` | `BuildWifi()` | Omitted if no wifi data |
| `{{SECTION_DISPLAY}}` | `BuildDisplay()` | Omitted if all empty |
| `{{SECTION_BATTERY}}` | `BuildBattery()` | Omitted if battery null |
| `{{SECTION_MOBILE_DATA}}` | `BuildMobileData()` | Omitted if hasSimSlot && hasWwan both false |
| `{{SECTION_PORTS}}` | `BuildPorts()` | Omitted if no enabled ports |
| `{{SECTION_INCLUDED}}` | `BuildSimpleSection()` | Omitted if empty list |
| `{{SECTION_NOTES}}` | `BuildSimpleSection()` | Omitted if empty list |
| `{{SECTION_CONDITION}}` | `BuildCondition()` | Always rendered |
| `{{SECTION_SHIPPING}}` | Always empty string | (Static shipping in template body) |

---

## CSS / Styling Approach

All styling is **inline CSS only**. eBay strips `<style>` tags from listing descriptions, so inline styles are mandatory.

### Font and Layout
```css
font-family: Arial, Helvetica, sans-serif;
font-size: 14px;
line-height: 1.45;
color: #111;
```

### Card Container
```css
border: 1px solid #e5e5e5;
border-radius: 12px;
padding: 18px;
background: #ffffff;
```

### Section Headings
```css
font-size: 16px;
font-weight: 800;
border-bottom: 1px solid #eee;
padding-bottom: 6px;
```

### Lists
```css
margin: 10px 0 0 18px;
padding: 0;
```

### Condition Badge (inline-styled, colors vary by grade)

| Grade | Background | Border | Text |
|-------|-----------|--------|------|
| Excellent | `#e8f5e9` | `#2e7d32` | `#1b5e20` |
| VeryGood | `#e3f2fd` | `#1565c0` | `#0d47a1` |
| Good | `#f1f8e9` | `#558b2f` | `#33691e` |
| Fair | `#fffde7` | `#f9a825` | `#f57f17` |
| ForParts | `#ffebee` | `#c62828` | `#b71c1c` |

Note: `GradePalette.cs` uses slightly different colors for the newer `ListingDocument` renderer:
- Excellent: `#f2fff5` / `#2ecc71` / `#1b5e20`
- VeryGood: `#f2f8ff` / `#1a73e8` / `#0b3a75`
- Good: `#f7f7f7` / `#9e9e9e` / `#333333`
- Fair: `#fffaf2` / `#f39c12` / `#7a4b00`
- ForParts: `#fff2f2` / `#e53935` / `#7f0000`

The newer palette is better-designed for eBay. The new Go tool should use this one.

### Shipping Section (left-border style)
```css
margin: 12px 0 0 0;
padding: 12px 14px;
border-left: 5px solid #9e9e9e;
background: #f6f9ff;
border-radius: 10px;
```

### Condition Guide Section (blue accent)
```css
border-left: 5px solid #1e10eb;
background: #8296ec;
border-radius: 10px;
```

Note: The condition guide background `#8296ec` is a vivid blue — this is intentional for visibility but may be visually loud. Consider toning down in the new tool.

---

## Sections Detail

### Quick Highlights
Renders as `<ul>` with `<li><strong>Label:</strong> value</li>` entries:
- CPU
- Memory (e.g. "16GB RAM")
- Graphics (all GPUs joined with " + ")
- Storage (size + interface type)
- OS (Windows product + build)

Minimum 2 items to render; otherwise omitted.

### Specifications (This Unit)
Detailed spec list:
- Model code
- Serial number
- Processor (CPU name)
- CPU cores / threads
- CPU max MHz (reported)
- Memory (exact GiB)
- Graphics 1/2/... (name + VRAM if available)
- Physical disk (model + size GiB)
- System drive (drive letter + FS + size + free)
- Windows (product + version + build.UBR + install date)

### Wi-Fi
- Generation (e.g. "Wi-Fi 5 (802.11ac)")
- Radios (space-separated list)
- Driver (vendor + version)

### Display
- Size (inches)
- Max resolution
- Refresh (Hz)
- Touch potential (Yes/No, from modelReference)

### Battery
- Design capacity (mWh)
- Full charge capacity (mWh with health % note)
- Cycle count
- Footer disclaimer: "Battery health is indicative only and reflects current measured capacity at time of testing."

### Mobile Data (Model Reference)
Only renders if model has WWAN or SIM slot potential.
- WWAN (potential): Yes (config dependent) / No / not expected
- SIM slot (potential): Yes (config dependent) / No / not expected
- Notes (free text)
- Footer disclaimer: "WWAN / SIM support is model-dependent and may require antennas, tray, and card not fitted to this unit."

**Important**: This section currently reports model-level capability only. The new tool should distinguish between "model can support WWAN" vs "this unit has WWAN hardware detected".

### Ports & Connectivity
Renders only ports with `enabled: true` from the ports array.
Format: `{count}× {name} (notes)`
Example: `2× USB-A (USB 3.2 Gen 1) (5Gbps)`

### What's Included
Simple list. Default items:
- "Laptop only"
- "Generic 65W USB-C AU Power adapter / charger"

### Notes
Simple list. Default items:
- Windows OEM license disclaimer
- "Photos form part of the description."

### Condition Section
Renders inline-styled box with:
- Overall grade badge (colored pill)
- Part-by-part condition list (lid, back, sides, keyboard, trackpad, screen)
- Optional free-text note

### Shipping (Static in Template)
Hardcoded in `default.html`:
- Free Parcel Post (Australia Post) with logo image from Wikimedia
- $10 flat fee Express Post (conflict: `run-html.zsh` says $23)
- Local pickup available (Newtown, NSW)

**Note**: The Australia Post logo is loaded from a Wikimedia Commons URL. This is an external dependency that may break. The new tool should embed or omit the logo.

### Condition Guide (Static in Template)
Five-grade guide:
- **Excellent** — looks near-new; no obvious marks
- **Very Good** — clean overall; minor wear hard to notice at normal distance
- **Good** — visible wear: light scratches/scuffs, small nicks, minor shine
- **Fair** — obvious cosmetic wear: heavier scratches, chips, dents
- **For Parts / Not Working** — sold as-is; no returns

---

## Template Engine

`HtmlTemplateEngine.cs`:
```csharp
public static string Apply(string templateHtml, IReadOnlyDictionary<string, string> tokens)
{
    foreach (var kvp in tokens)
        output = output.Replace("{{" + kvp.Key + "}}", kvp.Value ?? "");
    return output;
}
```

`HtmlRenderer.cs` (used by main pipeline):
```csharp
output = output.Replace(kvp.Key, kvp.Value, StringComparison.OrdinalIgnoreCase);
```

Key difference: `HtmlTemplateEngine` uses `{{TOKEN}}` format with exact-match replacement. `HtmlRenderer` uses the full `{{TOKEN}}` key in the dictionary and case-insensitive replacement.

Both work the same in practice since tokens are uppercase.

---

## Known Bugs and Issues

1. **`&bull;` double-encoding**: `BuildSubtitle()` in `HeadlineBuilder` uses `string.Join(" &bull; ", bits)`. When this string is later HTML-escaped by `Html.Escape()`, the `&` becomes `&amp;`, producing `&amp;bull;`. Fixed in `run-html.zsh` via `gsed`. **Fix**: Do not HTML-escape the subtitle if it already contains HTML entities, or use a separate mechanism for the separator.

2. **`VeryGood` without space**: `ConditionGrade.VeryGood` enum value serializes as `"VeryGood"` and the template renders it without space. Fixed in `run-html.zsh` via `gsed`. **Fix**: Use display names (e.g. a `[Description]` attribute or a `ToString()` method that returns "Very Good").

3. **Storage type hardcoded as HDD**: `HeadlineBuilder.BuildTitle()` always appends `HDD` regardless of actual interface:
   ```csharp
   storage = $"{marketed}GB HDD";
   ```
   **Fix**: Use `l.Specs.Storage.Primary.Interface` to determine display label.

4. **External image in template**: Australia Post logo from Wikimedia (`https://upload.wikimedia.org/...`). May be blocked by eBay or become unavailable. **Fix**: Remove or inline as base64.

5. **Shipping cost inconsistency**: Template says `$10 Express Post`; `run-html.zsh` says `$23`. **Fix**: Make shipping configurable from JSON.

6. **`ModelCatalog.ResolveOrFail()` calls `Environment.Exit(1)`**: Not testable. **Fix**: Return an error/Result type.

7. **Two parallel rendering pipelines**: `HtmlRenderer` (used by `RenderCommand`) and `ListingRenderer` (uses `ListingDocument`). The newer one (`ListingRenderer`) is more feature-complete but not wired in. **Fix**: Complete and use `ListingRenderer` / `ListingDocument` as the new standard, or unify into one.

---

## Mobile-Friendliness Assessment

The current template uses:
- No `@media` queries (they would be stripped by eBay anyway)
- Fixed `font-size: 14px` and `font-size: 22px` — readable on mobile
- `border-radius: 12px` — works fine on mobile
- No fixed widths — content is fluid
- eBay's native mobile rendering handles the outer page layout

**Assessment**: Adequate for eBay mobile display. The listing looks correct on mobile because eBay's mobile app and site both reflow the content. No changes needed for basic mobile compatibility.

---

## Wording to Preserve

The condition guide wording from `default.html` is well-crafted for eBay:

> **Excellent** - Looks near-new. No obvious marks; at most tiny hairline signs of handling.
> **Very Good** - Clean overall. If any wear exists, it's minor and hard to notice at normal viewing distance.
> **Good** - Visible wear such as light scratches/scuffs, small nicks, or minor shine on touch areas.
> **Fair** - Obvious cosmetic wear: heavier scratches, multiple chips, dents, or noticeable paint loss. Fully functional but clearly used.
> **For Parts / Not Working** - Sold as-is for parts or repair. Not fully functional, incomplete, or untested. Cosmetic condition may vary significantly. No returns.

The battery disclaimer:
> Battery health is indicative only and reflects current measured capacity at time of testing.

The WWAN disclaimer:
> WWAN / SIM support is model-dependent and may require antennas, tray, and card not fitted to this unit.

The Windows OEM license note:
> Windows is activated using an OEM license. Changes to Windows activation status depends on your Microsoft account / licensing and is not guaranteed.

All of these should be preserved in the new tool.

---

## Rendering Pipeline for New Go Tool

Recommended approach:

1. Embed `templates/default.html` using Go `//go:embed`
2. Use `strings.Replace()` or `text/template` for token substitution
3. Build section strings using `strings.Builder`
4. HTML-escape all user data before insertion
5. Do NOT escape the separator characters (`&bull;`) — handle them as raw HTML
6. Sections return empty string when data is absent; template tokens replaced with empty string
7. Grade colors should use the `GradePalette` values (newer ones from `GradePalette.cs`)
8. Condition wording guide is static — embed it in template, not code

The Go tool should produce identical or improved output compared to the C# version without requiring post-processing shell fixups.
