# LR984: fold unused high bits for table placement only

[LR982](../lr982/README.md) preserved the complete match bucket key.
Separate where a key is placed in a sparse table from what that key
means to the codec. Trial exactly one alternate placement,
`(key ^ (key >> 11)) * C`, storing and comparing the **unmodified**
22-bit key. A plain multiply modulo a power of two cannot recover
information from discarded higher bits. The fold can. Previous
positions were independently checked on every update against an
exact dictionary. Nine panels: two pinned replay families, plus
an independent pinned libzstd release tar prefix at identical sizes.

| Family | 4 KiB extra probes old → fold | 96 KiB | 384 KiB |
|---|---:|---:|---:|
| cURL | 1,718 → 310 | 4,928 → 1,553 | 6,344 → 2,943 |
| nginx | 2,274 → 311 | 8,280 → 1,154 | 5,759 → 1,957 |
| libzstd independent | 286 → 49 | 9,578 → 1,899 | 13,658 → 3,885 |

Maximum probes fell in every panel; for nginx tiny, 18 → 4.
None of these are timings or output replay receipts. The placement
transformation takes instructions and is not a universal hash claim.
Preserve the dense and simple sparse baselines in MA4146 native tests,
including long unsupported/no-model controls.
