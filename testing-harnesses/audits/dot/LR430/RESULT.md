# LR430: recurring-window benefit reproduced on official curl and nginx

Exact upstream release bytes for curl 8.14.1 and nginx 1.28.0, hashed and gzip-checked. The initial ordinary optimizer did **not** publish a usable representation for curl (negative receipt kept). The retry explicitly constructed and verified native GZIP roots for both unchanged archives, then used signed serving on those objects. This measures serving after publication, not automatic planner selection.

4,320 exact signed ranges, packed native mixed metadata and archive traffic, no fallback, deep Verify. Fixed 4 MiB charged cap, three balanced rotations on distinct windows versus repeated windows. This is an ordinary build and no device/RSS claim.

| Archive trace | 512 KiB window CPU / allocated vs off | 1 MiB window CPU / allocated vs off |
|---|---:|---:|
| Recurring windows | 0.497× / 0.555× | **0.370× / 0.467×** |
| Distinct windows with no reuse | 0.955× / 1.064× | **1.000× / 0.983×** |

The recurring arms each observed 64 window hits per cohort; the distinct trace had zero fills/hits in both. Metadata admission counts changed with budget, so do not attribute all CPU differences to decoded windows. The no-window native control LR428 remains a material negative at tight caps. Keep 1 MiB as a workload-specific experiment, not a default. LR432 measures the transition cost of choosing it only while archive reuse is present.
