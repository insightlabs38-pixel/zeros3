# DF25 ledger

Run token `2aa708f8bd709966208bca3b8d4cae37`; claim `8ebf507` on base `0b01148` (DF24 close).

## Reconciliation checkpoint (before implementation)

- **Baseline:** research/next `0b01148`. DF23 is closed by its report and qualification receipt (DF23_EFFECTIVE,
  legacy, before the marker protocol) and DF24 by `0b01148` (DF24_EFFECTIVE). Main is `2ac9cab`, unchanged.
  Host: 4 vCPU, 15 GiB, ext4, Go 1.27.0.
- **Already built (reused, not redone):** Z3 representations (tar, CAR, SQLite page tree, Merkle), B7 region
  discovery, B8 canonical gzip/zstd/ZIP streams, B9 grouped records and executable normalization, B10 deep
  streams (tar members, Parquet pages, SST blocks), DF16 v2 frame coding, DF23 LZRC cold packs, DF24 plan cache.
  The structural substrate the prompt asks for (common body, reader, planner, dependency model) exists. Its
  format kinds are opt-in.
- **Ranked bottlenecks found on the DF25 panel:**
  1. Compressed containers. .tgz histories are 0.54–0.57× under canonical streams, but these are opt-in: CPU is
     about 200× and they are not memoized.
  2. Go executables. Exact deltas pay 2.1× the oracle's incremental bytes, because pointers break copies.
  3. `.tar.xz`. No exact replay; the gap is the whole decoded redundancy.
  4. Base codec granularity on text and tar (DF23's chosen trade-off).
  5. DF24 plan-cache disk (5–80% of store bytes on small stores).
- **Changed assumptions:** structural reps add nothing over native deltas on uncompressed text, tar or SQLite. The
  generic gap is in-place drift (relocations, renumbered fields), not reordering or boundaries.
- **Adapted plan:** screen bsdiff-style residual copies with the native matcher and framing. Integrate them as an
  XD frame mode, chosen per frame by size. Freeze the admission rule, A/B against exact copies with cold
  allocation, CPU and signed reads, then confirm on untouched families.
- **Deferred:** canonical-stream promotion and plan-cache disk (DF26/DF27, see README), xz (no exact path).

## Milestones (all pushed under this token)

| commit | milestone |
|---|---|
| `41e694d` | panel builder, DF25 lanes; B6-family bench helpers renamed after DF22 shadowed `allocatedBytes` (they no longer compiled) |
| `560c323` | residual screen harness (yq 0.66–0.86, text 0.95–1.0 of the exact program) |
| `7868c0a` | XD v3 residual copies, `xd3`, default encoder, tests, fuzz |
| `de5a335` | frozen rule committed before dev A/B results |
| `eea406c` | diagonal-contiguous copies priced as one span (yq mixed CPU 1.79× → 1.36×) |
| `c07b49a` | dev receipts: rule passes |
| `8356c54` | holdout receipts, signed reads, docs, source map: **tested engine** |
