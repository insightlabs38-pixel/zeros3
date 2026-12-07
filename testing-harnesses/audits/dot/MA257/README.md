# MA257 complete: existing native planner reads both DEFLATE forms

**Interoperability evidence only; do not migrate real caches.** Use explicitly marked throwaway clones from MA256. For every eligible logical plan-cache frame, verify old identity and CRC, decode the original payload, rewrite its envelope with a valid stored DEFLATE block, and preserve its original key and timestamps. An unchanged native optimizer then loads the test store normally. This experiment never builds an altered producer-ID table for the reader.

| Fixture | Rewritten frames | Length bytes before → after | Allocated bytes before → after | Option hits; misses |
|---|---:|---:|---:|---:|
| Development | 28 of 38 | 233,328→243,832 | 356,352→356,352 | 18; 0 |
| Holdout | 44 of 54 | 256,150→276,801 | 438,272→438,272 | 31; 0 |

Exact candidate graphs and reuse counters matched both controls and cache-disabled graphs. No corrupted entries, recomputed options or cache rewrites were observed on reopen. This proves reader wire compatibility, not producer identity stability for a *new* binary, or the safety of bulk-rewriting a working cache. The separate LR159 study measures ext4 blocks after syncing, alongside codec clocks.
