# Changelog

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
