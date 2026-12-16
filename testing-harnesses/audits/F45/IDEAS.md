# F45 ideas beyond this scope

- A stronger standard-library-free-of-cgo D coder for decoded canonical streams (a zstd- or LZ+range-class codec
  in pure Go). The Go DEFLATE-6 pack codec prices VIIRS decoded data at 0.98 of the raw stored file and level-9
  files at 1.05; the value ceiling (shuffle + zstd-19) sits 18% under stored bytes. This is a codec project, not a
  container one.
- Value-level transforms for numeric arrays (byte shuffle per element width, Lorenzo or temporal prediction) as an
  opt-in representation of a decoded stream. F45 measured them only as ceilings; shuffle alone gives most of the
  gain on VIIRS, prediction and temporal deltas lose.
- A per-object, size-aware plan cache: on small-object Zarr it is 1-10% of allocation (5.2 MB on a 44 MB store).
- A restartable deflate representation (record encoder state at chunk-internal checkpoints) that would make range
  reads of re-encoded zlib pages cost a fraction of a chunk; only worth it if exact zlib reconstruction ever ships.
- Sharing decoded content between differently compressed or damaged copies of the same data (m-bad saw -17.6%),
  which is a dedup-across-encodings feature of its own.
