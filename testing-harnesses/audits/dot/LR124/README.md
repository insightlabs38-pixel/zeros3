# LR124: adjacent identical chunks are a sparse-object opportunity
Exact native CDC on the four pinned release pairs' latest TAR/gzip files and the Go compiler found no adjacent identical chunks. The libarchive TAR had about 1.9% repeated bytes and jq about 2.0%, all nonadjacent. A request-local lookahead cache would produce no hits on the other real release/binary lanes. A constructed 96 MiB sparse blob containing actual compiler and compressed release bytes had 67.37 MB of repeated bytes, of which 66.85 MB were immediately adjacent. The 32 MiB all-zero control had 128 references to one verified 256 KiB chunk. This is a sparse/repeated-data opportunity, not an ordinary all-object claim.

Collapse only consecutive immutable manifest references with identical length and SHA. Resolve and authenticate the referenced chunk through the existing CAS path once, then use those same owned bytes for each logical position. Cap the scan and never change the manifest. Compare charging the entire logical repeat span with charging just the single resident chunk. The latter preserves overlap with neighboring non-repeated work.

| Whole 24–96 MiB proof on ext4 P4 | Native started tasks / ms | Logical repeat charge | Single-chunk charge |
|---|---:|---:|---:|
| Curl TAR, distinct | 27 / 18.42 | 27 / 17.55 | 27 / 19.37 |
| Sparse mixed | 294 / 67.00 | 162 / 60.62 | 73 / 63.50 |
| All-zero | 128 / 27.51 | 4 / 20.78 | 5 / 20.71 |

At P2 the sparse mixed case ran 74.96 → 63.28 ms in the separately forced-pipeline test. Started tasks are not disk I/O counters, and the currently selected ordinary server can choose a serial reader at P2. Complete and unaligned range SHA matched, request counters returned to zero, and targeted race guards passed. Don't add a general duplicate cache. Advance only exact adjacent folding with single-buffer charge and native signed qualification.
