# MA1675 | Qualified capped LIST allocation bundle

Pinned source `6f3505b4ce112793e6ea6245bd2485b0f8933416`, engine Git blob `4eda202b6796f965c3d532772ecff10648ae3a61`. Apply this instead of stacking the independently sealed MA1667 and MA1674 artifacts.

- Reserve a bounded contents slice only for the first plain listing page.
- The signed LIST owns and reuses scratch only for its synchronous manifest timestamp reads, with a strict 64 KiB slice capacity. Oversized records are not kept in scratch. Prefix, pagination, cached/fallback manifests and all existing full verification paths are unchanged.

17 focused tests, 16 race tests, both Linux architectures. Includes exact signed concurrent GET/LIST in both manifest formats, manifest error/protocol fixtures, suffix replay, and explicit scratch cap and ownership. The generated producer checksum table is unchanged; only the source seal was refreshed. Zero-fuzz patch reconstruction reproduces the tested source.

[Signed list reservation evidence](../MA1665/RESULT.md) and [scratch holdout](../MA1673/RESULT.md) are separate baselines; do not add the percentages. This is primarily an allocation patch, not a general p95, cold-disk, or storage-format claim.
