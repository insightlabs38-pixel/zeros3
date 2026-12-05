# MA89: Exact Parquet range replay

**EFFECTIVE.** DF40 71441eebdf2d614abc7c912fd19a150460d65c1b, lines 126286–126835. [Qualified patch](patches/qualified-after-ma88.patch) applies on the MA88 stack. Original recipe, component verification and output bytes remain unchanged.

| Warm, already-parsed recipe | Before → after |
|---|---:|
| 1,024 columns, 128-byte data read | 114,328 → 24,952 B/op; paired time 0.459× |
| Same table, 4 KiB data read | 301,504 → 157,328 B/op; paired time 0.691× |
| Same table, 4 KiB footer read | 74,096 → 384 B/op; ~28.2 → 0.34 µs median |
| Arrow Snappy V2, whole replay (parts panel) | 4.96 → 3.57 MB cumulative allocation |
| NYC small-page Zstd, whole replay (parts panel) | 23.69 → 16.24 MB cumulative allocation |

- **I/O correctness:** local sinks which returned short writes were previously reported as success; they now return the short-write error in either scheduling mode. A later source failure no longer obscures an earlier ordered writer failure. An interior empty slice no longer reconstructs a page, cutting four component reads and a write call to zero. Definition runs share the same seek and sequential bounds checks.
- **Working set:** count non-null levels while expanding each run, pre-size fixed-width value records within the existing bounds, and build one predicted dictionary index instead of keeping a separate seen set. Check each physical part's combined length before emitting the requested portion. In very wide tables, initialize decoder columns only when the narrow range actually touches them; leave wide spans on the existing dense path.
- **Queue budget not retained:** a physical NYC LZ4 lane had ~5.21 MB across four queued jobs under the explicit input/output cost model. The tested per-read cap keeps that estimate within 4 MiB, allowing a serial oversized job, but elapsed time was mixed at 4 and 8 clients. It is neither an RSS cap nor a global admission guarantee.
- **Qualification:** 616 successful source range/mode slices across 11 physical files, 72 additional wide slices and 16 concurrent NYC LZ4 slices. Existing Brotli q11 remains a fallback. Four identical native root recipes, 16 matching signed responses after reopen and deep verification, local writer and exact cell checks, race suite, standalone build/vet and zero-fuzz patch verification. Allocation readings are cumulative; do not extrapolate parsed-recipe footer timing to cold network requests.

[Reproduce](code/run.sh), [raw measurements](raw/timed.txt.gz), [summary](raw/summary.tsv), [exact receipts](raw/exact.txt.gz). LR53 examines recent columnar packing before MA90 resumes at DF40 line 126836.
