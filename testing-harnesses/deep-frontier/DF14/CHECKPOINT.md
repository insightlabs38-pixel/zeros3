# DF14 checkpoint

Status: CLOSED · native opt-in ordinal locator and verified
sidecar economics.

- Preregistration is at `8cda7f5`, the native metadata audit at
  `1b5b359`, and the alternative and confirmation freeze at
  `242e311`.
- The native ordinal sidecar uses exact canonical pack index rows.
  Existing formats, readers and default startup paths are preserved.
  The optional builder uses bounded spills and shortest-run merges.
- At 1,048,576 unique records, sidecar allocation fell from
  68.17 to 11.55 MB and resident locator arrays from 9.44 to
  3.15 MB. Positive and equal-tag collision reads cost more.
- Both independently acquired authentic runs agreed on all 12
  complete allocations. The placed caniuse and Hello fine stores
  were about 8% smaller with ordinal generations than FB06 tags.
- The MDN fine-store ordinal reduction was 2,109,440 B versus
  FB06. The compact-pack alternative remains research-only.
- Focused race, native GC, relocation, interrupted publication,
  old-reader, bounded fuzz and single-file build passed.
- DF14 ends the authorized scope. Later-batch implications are
  preserved in the report.

[Report](README.md) · [Method](METHOD.md) · [Reproduction](REPRODUCE.md) · [Evidence](raw/)
