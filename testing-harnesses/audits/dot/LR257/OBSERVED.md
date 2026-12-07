# LR257: contiguous identical headers are a real, codec-dependent opportunity
The discovery run contains 33 byte-exact native whole-replay receipts covering 10,627 page-header occurrences. Three additional fixture names are separately excluded (no logically decodable chunks for gzip and Brotli q11; 2,048 chunks above the producer limit). A corrected harness reruns all receipts and marks only those exact typed cases as excluded. This stage is valid scoped observations, not a claim of an entirely green initial suite.

| Corpus | Objects | Headers | Adjacent exact repeats | Last-four exact repeats |
|---|---:|---:|---:|---:|
| ISOLET uncompressed | 10 | 6,170 | 6,160 | 6,160 |
| Actual DuckDB HAR uncompressed | 3 | 1,410 | 1,404 | 1,404 |
| Actual DuckDB HAR Zstd | 3 | 1,410 | 5 | 18 |
| Mixed narrow parquet fixtures | 14 | 469 | 0 | 2 |
| Synthetic plain widths | 3 | 1,168 | 1,165 | 1,165 |

The compression contrast matters: all prior parsed headers would identify some additional Zstd matches, but bounded recent-hashless probes barely help. No case for a general cache. [MA493](../MA493/PLAN.md) follows the preregistered threshold with a single-operation last-header memo. This addresses native header re-materialization, not source papers' format changes or database predicate pruning. [Raw per-object receipts](raw/observed.txt).
