# LR820: implicit pack offsets save bytes mainly in tiny-record stores

[CloudTS (FAST 2026)](https://www.usenix.org/system/files/fast26-zhang-kai.pdf)
separates compressible repeated metadata from payloads.
[RubikFS (FAST 2026)](https://www.usenix.org/system/files/fast26-huang.pdf)
uses an index to restore file order after offline physical sorting.
This experiment does not reorder payloads or borrow either format:
it holds every hash and codec fixed, reconstructs cumulative record
offsets, and tests deflating only the two sizes and codec column.

The standalone encoding restored original native index bytes on
787,722 physical records. Pack SHA-256 and both index/footer CRCs
were checked before analysis. Each representation is charged a
12-byte envelope, with unchanged rows as the baseline fallback.

| Physical fixture | Existing index → split level 1 | Savings over pack files |
|---|---:|---:|
| Natural release archive | 20,852 → 14,004 B | 0.53% |
| Natural object history | 31,252 → 20,345 B | 0.39% |
| Wide packed archive reads | 14,976 → 9,552 B | 0.03% |
| Authored 64-byte archive pieces | 6,815,744 → 4,201,024 B | 15.11% |

These are logical projections, not allocated blocks or a faster
open. Pack IDs hash the index: an actual format would change pack
identities, require new bindings and temporarily retain old bytes.
This does not justify that change on the natural fixtures. Preserve
the exact accounting for any future genuinely tiny-record workload.
