# CLAUDE.md

## Purpose

This repository contains legacy tooling for generating eBay listings for refurbished PCs and laptops.

The goal of this project is to consolidate all legacy functionality into a single modern cross-platform console application.

Claude's role in this repository is to:

1. Review and understand all legacy applications and shell scripts.
2. Extract and preserve useful business logic.
3. Design and build a new unified application.
4. Build automated tests.
5. Maintain architecture documentation and session memory.
6. Gradually replace all legacy tooling with a clean maintainable system.

---

# Existing Repository Structure

```text
./legacy
    /PcDumpTool
    /PcInventoryTool
    /eBayListingGenerator
```

---

# Legacy Application Overview

## PcDumpTool

Old Windows-oriented utility.

Purpose:

* Capture PC hardware/system information.
* Export machine information to `.txt`.
* Used historically as the source for eBay listing generation.

Problems:

* Output format is inconsistent.
* TXT parsing is brittle.
* Difficult to extend.
* Not structured for automation.

---

## PcInventoryTool

Attempted replacement for both:

* PcDumpTool
* eBayListingGenerator

Purpose:

* Capture machine hardware information.
* Save structured JSON output.
* Use machine metadata and GitHub-hosted data sources.
* Generate eBay-ready HTML reports/listings.

Important:

This project contains useful logic and ideas that should be reused where appropriate.

---

## eBayListingGenerator

Purpose:

* Convert machine JSON data into HTML listings.
* Uses converted TXT → JSON data.
* Builds eBay-compatible listing templates.

Contains:

* Business logic
* HTML templates
* Config handling
* Product metadata handling

Important configuration may exist in:

```text
./legacy/eBayListingGenerator/config.json
```

Claude should inspect this file early.

---

# New Unified Application

Claude should design and build a completely new application.

The new system should replace ALL legacy tooling.

---

# High-Level Goals

Build a single console application that can:

1. Capture machine hardware data on Windows.
2. Export structured JSON.
3. Generate eBay HTML listings from JSON.
4. Run on:

   * Windows
   * macOS
5. Share logic cleanly between platforms.
6. Be testable and maintainable.
7. Preserve compatibility with legacy data where useful.

---

# New Directory Structure

Claude should create and maintain:

```text
./src
```

This directory becomes the new primary application source tree.

Suggested structure:

```text
./src
    /app
    /capture
    /html
    /templates
    /platform
    /github
    /psref
    /tests
    /docs
    /memory
```

Claude may refine this structure as needed.

---

# Session Memory

Claude should maintain persistent project memory in:

```text
./src/memory
```

This directory should contain:

* Architecture decisions
* Reverse engineering notes
* Legacy behavior notes
* Data format discoveries
* TODO lists
* Migration progress
* Known edge cases
* Hardware detection findings
* Parsing rules
* Test coverage progress

Suggested files:

```text
./src/memory/architecture.md
./src/memory/legacy-findings.md
./src/memory/todo.md
./src/memory/data-model.md
./src/memory/hardware-detection.md
./src/memory/html-generation.md
```

Claude should update these files continuously during development.

---

# Core Functional Requirements

## 1. Hardware Capture

The new application must:

* Run on Windows.
* Capture detailed machine hardware information.
* Export JSON.

Should detect:

* CPU
* RAM
* Storage
* GPU
* Screen size
* Resolution
* Battery health (if available)
* Serial number
* Machine model
* Machine type
* Build number
* WiFi hardware
* Bluetooth
* Ethernet
* Webcam
* Keyboard backlight
* Touchscreen
* Fingerprint reader
* WWAN capability
* 3G/4G/LTE modem presence

Especially important:

The application should determine whether a machine contains a WWAN card.

This is a critical business requirement.

---

# Lenovo Identification Requirements

The system must capture and preserve identifiers such as:

```text
20L9001MUS
```

And also machine family information such as:

```text
T580 ThinkPad (type 20L9, 20LA)
```

These identifiers are critical for:

* PSREF lookup
* Product metadata enrichment
* Accurate eBay listings

---

# GitHub Metadata Integration

The application should retrieve additional machine metadata from a GitHub-hosted JSON database.

Claude must:

1. Locate existing metadata references in legacy code.
2. Reuse useful formats where possible.
3. Improve and standardize schema design.

If metadata is missing from GitHub:

The application should produce a warning.

Example:

```text
WARNING:
No metadata found for machine type 20L9001MUS.

Please retrieve specifications from Lenovo PSREF and add a metadata entry.

Detected:
T580 ThinkPad (type 20L9, 20LA)
```

---

# PSREF Workflow

When GitHub metadata is missing:

The system should display enough information to manually retrieve specs from Lenovo PSREF.

This workflow is important and should be preserved.

Claude should eventually design a clean metadata contribution workflow.

---

# Machine Condition Capture

When capturing hardware JSON:

The application should interactively prompt the operator for condition information.

Examples:

* Screen scratches
* Keyboard wear
* Battery condition
* Missing charger
* Cracks/chips
* Dead pixels
* BIOS lock
* Cosmetic grade
* Functional issues

This condition data should be saved into the JSON output.

Later:

HTML generation should automatically adapt wording based on machine condition.

Example:

* Excellent condition
* Good used condition
* Battery health warnings
* Cosmetic wear disclaimers

---

# HTML Generation

The new application should generate:

* Clean
* Modern
* Consistent
* eBay-compatible HTML

Requirements:

* Mobile-friendly
* Structured sections
* Condition-aware wording
* Machine-specific specifications
* Feature highlights
* Upgrade information where applicable

Claude should preserve useful templates and wording from legacy tools.

---

# Legacy Reverse Engineering

Claude should:

* Review all shell scripts (`.sh`, `.zsh`)
* Document workflows
* Identify duplicated logic
* Identify broken assumptions
* Preserve valuable business rules

Do NOT blindly port legacy code.

Instead:

* Extract intent
* Redesign cleanly

---

# Architecture Expectations

The new application should prioritize:

* Modularity
* Testability
* Clear data models
* Strong typing where possible
* Cross-platform compatibility
* Minimal external dependencies
* Structured logging
* Deterministic output

---

# Language Recommendation

Preferred implementation language:

```text
Go
```

Reasoning:

* Excellent Windows support
* Easy cross-compilation
* Single binary distribution
* Strong JSON support
* Good CLI ecosystem
* Good testing support

Alternative acceptable options:

* Rust
* C#

Avoid:

* Bash-only solutions
* Python-only runtime dependency chains
* Electron

---

# CLI Design Goals

The final application should behave similarly to:

```bash
inventory capture
inventory generate listing.json
inventory validate listing.json
inventory enrich listing.json
```

Potential commands:

```bash
inventory capture
inventory generate-html
inventory validate
inventory enrich
inventory sync-metadata
inventory inspect
inventory migrate-legacy
```

---

# JSON Design Goals

JSON should be:

* Human-readable
* Stable
* Versioned
* Extensible

Suggested top-level structure:

```json
{
  "schemaVersion": 1,
  "capturedAt": "",
  "machine": {},
  "hardware": {},
  "condition": {},
  "metadata": {},
  "listing": {}
}
```

Claude may improve this design.

---

# Testing Requirements

Claude must build tests.

Required:

* Unit tests
* Parsing tests
* JSON schema validation tests
* HTML snapshot tests
* Hardware detection tests where possible

Suggested structure:

```text
./src/tests
```

Goal:

High confidence and deterministic output.

---

# Migration Strategy

Claude should proceed in phases.

---

## Phase 1 — Discovery

Tasks:

* Inspect all legacy applications.
* Document architecture.
* Identify reusable logic.
* Identify config/data formats.
* Build understanding.

Deliverables:

* Discovery documentation
* Legacy workflow notes
* Initial architecture proposal

---

## Phase 2 — Data Model Design

Tasks:

* Design unified JSON schema.
* Define metadata format.
* Define HTML generation pipeline.

Deliverables:

* Stable schema draft
* Example JSON files
* Metadata schema

---

## Phase 3 — Hardware Capture

Tasks:

* Build Windows capture engine.
* Implement JSON export.
* Add interactive condition prompts.

Deliverables:

* Working capture CLI
* Sample outputs
* Detection tests

---

## Phase 4 — HTML Generation

Tasks:

* Build listing generator.
* Build templates.
* Integrate metadata enrichment.

Deliverables:

* eBay HTML generator
* Snapshot tests
* Template system

---

## Phase 5 — Migration + Cleanup

Tasks:

* Replace legacy workflows.
* Add importers/migration tools if useful.
* Deprecate old systems.

Deliverables:

* Migration documentation
* Stable release candidate

---

# Expectations for Claude

Claude should:

* Think architecturally.
* Preserve business logic.
* Reduce complexity.
* Avoid unnecessary rewrites.
* Maintain detailed notes.
* Continuously improve documentation.
* Build incrementally.
* Prefer reliability over cleverness.

Claude should NOT:

* Delete legacy code prematurely.
* Assume undocumented behavior is unimportant.
* Hardcode machine-specific assumptions.
* Ignore edge cases from old workflows.

---

# Immediate First Tasks

1. Inspect all legacy directories.
2. Review all `.sh` and `.zsh` scripts.
3. Locate:

   * config files
   * metadata formats
   * JSON schemas
   * HTML templates
4. Create:

   ```text
   ./src
   ```
5. Create:

   ```text
   ./src/memory
   ```
6. Begin architecture documentation.
7. Propose initial JSON schema.
8. Identify candidate implementation language/runtime.
9. Build a migration plan.
10. Begin test strategy planning.

---

# Long-Term Vision

A single professional inventory + listing generation platform that:

* Captures machine data reliably
* Produces high-quality listings automatically
* Maintains centralized metadata
* Minimizes manual work
* Improves listing consistency
* Simplifies refurbishment workflows
* Replaces all current legacy tooling
