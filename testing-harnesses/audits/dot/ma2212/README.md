# MA2212: Shape aggregate origin throughput for the one-page bridge

Use the real multi-stub bundled fixture with adaptive link handling enabled. A local proxy adds 8 ms per GET in both arms and, in the capped profile, shares a 12.5 MB/s (100 Mbit/s) delivery queue across all GET bodies. This is a controlled emulation, not a production cloud throughput measurement. All 60 signed responses matched.

| Lane | GETs stock/bridge | Origin bytes stock/bridge | Paired wall ratio uncapped / capped |
|---|---:|---:|---:|
| Whole | 7 / 6 | 2,183,592 / 2,199,976 | 0.613 / 0.994 |
| Wide | 6 / 5 | 1,458,176 / 1,474,560 | 0.935 / 1.071 |
| 4 KiB | 1 / 1 | 32,768 / 32,768 | 1.000 / 1.000 |

Whole improved 5/5 without bandwidth capping. Wide slowed in 5/5 capped pairs despite one fewer GET. Real nginx and zstd release histories in MA2210 did not save any GETs for the one-page bridge. Preserve the evidence and experiment, but do not select a new default.
