# LR413: compact typed Parquet representation nearly halves retention

A test-only 96-byte segment stores one raw slice for mutually exclusive frame/header cases, compact indexes and flags, and a sidecar only for explicit layout arrays. All original typed fields were exactly reversible on the six observed roots; selected native ranges reproduced the original bytes. No storage format changed.

Both wide 3,458-segment fixtures charged **1,470,376 → 751,112 B**; independent GC-held heap was **~1.50 MB → ~0.762 MB** each. The pair now fits in a 2 MiB typed budget. The original parsed representation still has to validate once. This test inflated the whole compact recipe to prove equivalence, so it did not demonstrate a viable request-time cost. MA1098 tests selective rehydration only for overlapping segments in actual signed ranges, with both compact and full recipes subject to the same shared-cache budget and per-entry cap. Small roots have noisy direct GC deltas; no small-root RSS claim.
