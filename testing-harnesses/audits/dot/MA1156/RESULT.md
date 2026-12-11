# MA1156: DF70's cache-miss mismatch also occurs on pristine source

Repeated only the unmodified `TestDF70PrefetchCachedPieces` 16 times per build, without other tests. Exact closed DF69/70 baseline: **12 pass / 4 fail**. MA1153 typed-metadata trial: **10 pass / 6 fail**. All ten failures were the same shape: no-prefetch reports two store-cache misses, prefetch reports three or four. Piece reads, fetched bytes, shared hits and store-cache hits were identical in every failed comparison, and no run reported a byte mismatch.

The typed port is not required to reproduce the mismatch; these small samples do not establish that the port changes its frequency. Leave MA1153's full current-source qualification held pending a stable control. Keep the failed receipts, not a weakened test.
