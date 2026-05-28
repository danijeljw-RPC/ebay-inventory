# Changelog

## v0.3.2 - 2026-05-29

- Added battery full charge capacity, design capacity, and health percentage versus design capacity to JSON and HTML listing output.
- Added machine port listing from catalog metadata in HTML listing output.
- Added automatic listing notes for OEM Windows activation and photos forming part of the description.
- Changed Australia Post Express shipping from $23 to $10.
- Updated condition rendering so all condition check items appear in the bottom condition box regardless of rating.
- Added a built-in condition guide to generated listing HTML.

## v0.3.1 - 2026-05-29

- Implemented `inventory enrich <file.json>` so captured inventory files can be enriched after capture.
- Fixed the manual enrichment recovery path that previously returned `enrich: TODO: not yet implemented`.
- Improved catalog lookup failure handling so missing or unreachable catalog metadata reports actionable errors.
- Fixed catalog URL: was pointing to `config.json` (404), now correctly points to `catalog.json`.

## v0.3.0 - 2026-05-29

- Added automated Windows release workflow.
- Added tag-derived release versioning.
- Added Windows executable artifact packaging.
- Added SHA256 checksum generation for release artifacts.
