# MA1921: Real unmodified sparse extents limit the memo's stage gain

Second holdout under normal PUT storage (no per-chunk salts). Genuine
mixed code, long contiguous zero extents with a unique object tail, and
a brief repetitive prefix followed by varied data. All 24 complete
catalog/run receipts matched. Compare MA1907 to the dual-sample gate.

| Stage | CPU ms old→two probes | Wall |
|---|---:|---:|
| Authentic | 56.05→53.48 | 58.09→56.31 |
| Prefix-only | 57.23→58.74 | 61.61→61.55 |
| True zero extents | 94.17→88.52 | 97.20→90.67 |

Four rotated pairs; synthetic exact memo-reader gains shrink in the
full stage. Keep the original MA1907 default. A separate exact
all-zero-block skip can test this narrow repeated-data opportunity
without retaining a per-hash memo.
