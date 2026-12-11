# MA1417: preserve raw-sample decisions without a prefix array

Test-only on DF71/72. Compute live byte total during compaction, resolve the same seeded positions in monotone stratum order, then sample/read in the original order. All compared sample digests (ordered), float bits, budget errors and payload byte counts matched with both plain and blocked codecs over five budgets. Nothing changes about the selected record or acceptance threshold.

| Native pack shape | Eligible packs | Median allocation | Median warm wall | Faster |
|---|---:|---:|---:|---:|
| Many small mixed | 10 | 1.89→1.84 MB | 4.64→4.15 ms | 6/7 |
| Wide cold mixed | 6 | 2.331→2.329 MB | 8.83→8.68 ms | 3/7 |
| Dense near budget | 2 | 2.30→2.20 MB | 2.38→2.65 ms | 1/7 |

The dense case's 4.3% allocation saving came with consistently slower scans. Wide cases barely allocated less. Retain the working experimental source, but do not change default or treat a small-pack-only screen result as whole maintenance performance. The sampler still loads the validated index, checks liveness and really compresses the same sampled bytes; those costs dwarf the prefix table in several shapes.
