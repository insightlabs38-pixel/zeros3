# MA4490: Vortex and Parquet physical retention reverse by edit type
Pristine DF117/118 ordinary CDC only. Every cohort starts with the same logical 8,192-row Arrow baseline encoded in its own format. Actual six independent ext4 stores, signed reads before/after explicit history prune and ordinary GC, and reopened deep Verify passed ordinary/race. st_blocks allocation matched across both runs.

| Change | Parquet extra retained bytes | Vortex extra retained bytes | Parquet total after prune/GC | Vortex total after prune/GC |
|---|---:|---:|---:|---:|
| One edited field | 196,608 | 110,592 | 3,784,704 | 1,802,240 |
| Scattered edits | 1,028,096 | 1,617,920 | 4,616,192 | 3,309,568 |
| 256-row append | 212,992 | 1,884,160 | 3,801,088 | 1,912,832 |

Baseline allocations were 3,592,192 Parquet and 1,695,744 Vortex. Vortex stays absolutely smaller for this input, but its *incremental* append cost is 8.85× Parquet. The append stores visibly differ on reclaim: ordinary GC recovers about 1.67 MB allocated Vortex after old-version expiry, but only one 4-KiB block for Parquet. Single/scattered Vortex prune also frees only one block. Check partial-pack rewriting separately (MA4500), rather than describing logical fs history deletion as physical reclamation.

No external dataset, structured Vortex producer, serialization format change, or generalized storage claim. The LR1086 input hashes, actual physical counters and reproduction source are preserved.
