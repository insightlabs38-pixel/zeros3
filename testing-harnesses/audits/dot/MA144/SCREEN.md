# Initial proof allocation screen

The original 384 KiB fixture was rejected by the incumbent at pack validation (native limit is 256 KiB). No invalid fixture enters the timing cohort. Initial binaries are restricted to the four valid paired case widths/codecs below; the refreshed fixture uses the legal 256 KiB bound.

At 64 KiB with two workers, 36 samples/variant across six alternating cohorts on the same core mask:

| Proof codec | MA143 alloc | Input-only alloc | Dual alloc | Dual wall/base |
|---|---:|---:|---:|---:|
| Raw | 14.16 MB | 0.27 MB | 0.27 MB | 0.393× |
| DEFLATE | 12.67 MB | 12.60 MB | 0.15 MB | 0.676× |
| Blocked DEFLATE | 13.26 MB | 12.82 MB | 0.31 MB | 0.872× |

Input-only leaves decoded bytes fully allocated, and blocked dual still has decoder bookkeeping. Initial raw 4 KiB ratios 0.87–0.92×. These are packed-proof timings only, and the receipt preserves wide min/max tails. Final branch candidate prices the on-disk header separately (no power-of-two round-up merely for header bytes), retains at most 128 KiB per body per worker, and falls back to temporary storage for the valid upper tail. Qualification is pending for that exact refined variant.
