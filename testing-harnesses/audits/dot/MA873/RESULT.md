# MA873: immutable-head SST parse savings reproduced on six independent tables
Native RocksDB format-5 fixtures contain sorted 512-byte values from pinned public source release snapshots. Compared strictly with the qualified MA866 single-parse adapter, not the original duplicated native parser. Two writer block targets (actual block counts below), nine interleaved pairs and 16 exact native ranges per arm: **1,728 timed reads**. The direct shortcut was exercised for every candidate and separate untimed native component/byte counters matched.

| Source / target | Blocks | CPU ratio | Allocated byte ratio | CPU pairs won |
|---|---:|---:|---:|---:|
| curl / 4 KiB | 4,860 | .954 | .722 | 6/9 |
| curl / 16 KiB | 1,142 | .836 | .685 | 8/9 |
| jq / 4 KiB | 783 | .854 | .822 | 8/9 |
| jq / 16 KiB | 181 | .920 | .868 | 7/9 |
| nginx / 4 KiB | 2,091 | 1.003 | .731 | 3/9 |
| nginx / 16 KiB | 487 | .876 | .759 | 6/9 |

Allocation reduction generalizes (13–32%), and no CPU median regressed more than 0.3%, but timing is not a universal win. Advance the range-only immutable-head candidate to clean hard-codec, identity and exact acceptance qualification. No trailer scratch, whole-object changes, persistent cache, or changed reader limits.
