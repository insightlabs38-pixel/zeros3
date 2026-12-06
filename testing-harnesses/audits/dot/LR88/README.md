# LR88: exact adjacent range reads for packed proof

**PROMISING for integration; no engine patch selected.** Use known sealed-pack offsets in the existing deep-check order. Read contiguous records together under a 256 KiB/32-record bound, then run the unchanged header, codec and logical digest checks on each record. This is neither speculative GET prefetch (LR75/LR80) nor full physical pack scan (MA128).

| Native fixture | Individual | Strict contiguous | Charged bytes, both |
|---|---:|---:|---:|
| Real reachability of ordinary multi-version packs, scoped ReadAt | 213 | 62 | 13,037,790 |
| Selected Go source, generated SQLite/CAR layouts, scoped ReadAt | 71 | 29 | 5,924,519 |
| Authenticated cold loopback, cache off, actual GETs | 135 | 42 | 8,691,552 |
| Authenticated cold loopback, 64 MiB page cache, actual GETs | 133 | 42 | 8,699,787 |

Actual loopback transport medians were 0.65× and 0.62× for the two cache settings; only a scoped read/verify pass, not full Verify or real cloud. All six rotated transport cohorts had identical GET counts and equal charged bytes within each cache setting. Warm native ordinary local wall was ~0.97× despite fewer scoped calls; coalescing is not a demonstrated general local speedup.

A 32 KiB budget-gated gap was no better than contiguous in either real reachability fixture or transport. The 540-cell model and 540 brute-force oracle checks explain why: most demand was contiguous or gaps were expensive relative to a run. Controlled sparse or periodic-hole layouts occasionally benefit from optional extra bytes but did not justify this complexity in a native candidate.

The lab proved every requested record and preserved independent fallback: one damaged record in a six-record read fell back through normal duplicate logic, without retrying its five good neighbors. Eight repeated ordinary tests, separate cold normal run and four targeted race tests passed. Engine source unchanged. Real concurrent Verify integration, exact stale-snapshot rejection, reader cap and full-path measured gain still need MA146.
