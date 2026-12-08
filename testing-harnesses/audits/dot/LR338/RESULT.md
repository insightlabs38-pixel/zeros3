# LR338: read pricing pays after TypeBox prune; still hold any preset
**Causal diagnostic, no production policy selected.** The four frozen grouped DF55 policies ran twice on TypeBox and Vue runtime-core. All 576 signed reopen ranges, 3,048 exact whole current/history/survivor reads, and 32 deep proofs passed; 968 historical versions were actually pruned. Every arm repeated the same raw graph digest within its cohort. These are known cohorts, reopen-cold at the engine layer, not disk-cold or a fresh blind holdout.

| TypeBox policy | Delta records | Allocated bytes after prune | Post-prune signed 4 KiB p50 by repeat |
|---|---:|---:|---:|
| Archive | 100 | 409,600–413,696 | 937–1,009 µs |
| Read-priced | 2 | 385,024 | 415–571 µs |
| Survivor-priced | 100 | 405,504 | 822–1,248 µs |
| Both | 2 | 385,024 | 904–973 µs |

The read price alone cut 6.0% against the previous layout-only retained floor (409,600) and beat both archive repeats after prune. Before prune the first-read brackets still overlapped (534–883 vs 727–1,010 µs), and read pricing raised the pre-prune footprint from 421,888–425,984 to 454,656. The combined policy got the same retained size but did not reproduce the timing advantage. The distinction between retention and live-history costs is material.

Vue's retained allocation was exactly 278,528 bytes for all four policies, with no robust post-prune timing advantage. Read and combined pricing used 22 instead of 27 delta records, but paid 49,152 more bytes before prune than archive. These results favor preserving a choice between existing policy knobs and keeping the archived store/current-only objectives separate. None cleared the frozen cross-stage gate; avoid a blanket heavier read price. A fresh cohort and less noisy first-read method would be needed before adopting a preset.
