# MA2806: bounded pack-index staging preserves every written byte

The writer previously assembled all 52-byte index rows at once.
Stream 1,024 rows at a time through the existing pack writer with
incremental CRC-32C; retain the small-path implementation.
No row, payload, header, footer, order or checksum format changes.

120 native builds: V1 and V2; 8, 1,024, 1,025 and 65,536
records; plus 4,096 genuine mixed raw/compressed records.
Each input cell matched one complete file SHA-256, exact parsed
index rows, footer identity and body hash. Payload was flushed
before timing to isolate index/final sync work.

- 65,536 rows: finish allocated ~3.35 MB less (about 71%)
  for either format. Paired CPU 0.688/0.727×, wall 0.615/0.659×.
- 4,096 mixed rows: ~156 KB less finish allocation. Timing mixed.
- 1,025 rows: no meaningful memory gain. Even some unchanged tiny
  controls varied in short timings. Prefer a higher dense-pack cutoff
  and qualify the complete builder and publish path separately.

No on-disk space saving or whole-store improvement is inferred:
the successful result here is bounded temporary staging with exact bytes.
