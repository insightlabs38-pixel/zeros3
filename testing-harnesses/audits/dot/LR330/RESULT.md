# LR330: fixed moderate local groups transfer on two native holdouts

The frozen eight-root, 64 KiB bound was not retuned. Three disjoint adjacent release pairs, all 214 native current/historical reads and three Verify-deep passes exact. Then 203 actual non-delta roots, 1,218 native LZRC route checks across three fixed lanes and two bit-identical repeats. Same Go coder, paid root/encoding/metadata model and native CDC+pin encoded payload denominator as earlier.

| Holdout (non-delta roots) | Native root payload | Local ≤64 KiB charged model | Max decoded component | Worst cold-file bytes: independent → local |
|---|---:|---:|---:|---:|
| curl (133) | 274,268 B | 245,812 B (−10.4%) | 48,827 | 21,637 → 21,637 |
| nginx (24) | 74,354 B | 64,861 B (−12.8%) | 65,536 | 7,881 → 14,111 |
| jq (46) | 130,522 B | 125,280 B (−4.0%) | 34,892 | 13,349 → 13,349 |

Two families clear the predeclared 5% screening margin; jq does not. The original global component still wins simulated storage with maxima 175–371 KB decoded and worse cold-byte behavior. The bounded lane retains 100%, 100%, and 94% of its paid shared component bytes in the deletion shadow, so the ownership/rebuild issue is not solved. No signed-latency, whole-store or physical savings claim: this is sufficient to justify an ownership + I/O pilot, not a production setting. [Sparse page probe](../LR329/RESULT.md) ruled out treating large global components as trivially reclaimable.
