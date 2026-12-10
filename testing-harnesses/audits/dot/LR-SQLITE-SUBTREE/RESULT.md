# LR-SQLITE-SUBTREE: logical tree packing fails mixed-layout promotion

Two actual SQLite files passed integrity and exact SHA-256 reconstruction. The candidates physically order the same unique pages by physical offset, digest, or real DBSTAT B-tree paths; all use the same record-price model. DBSTAT geometry supplies **synthetic** read sequences, not live SQL traces. Lower is better. Selected 128 KiB results:

| Fixture | Lane | Sum of distinct packs per access | p95 packs | Four-pack cache misses |
|---|---|---:|---:|---:|
| dense-512 | subtree-interval | 395 → 361 | 2 → 2 | 80 → 63 |
| dense-512 | mixed | 4750 → 4741 | 17 → 17 | 4956 → 4947 |
| dense-512 | file-sequential | 362 → 502 | 2 → 3 | 63 → 71 |
| overflow-4096 | subtree-interval | 81 → 67 | 4 → 3 | 58 → 45 |
| overflow-4096 | mixed | 516 → 509 | 18 → 18 | 564 → 546 |
| overflow-4096 | file-sequential | 87 → 112 | 3 → 5 | 55 → 68 |

The B-tree layout helps pure subtree runs but is near flat on mixed runs and measurably worse on whole-file sequential access. At 1 MiB the pure benefit mostly shrinks; at 32 MiB both fixtures fit one pack and all layouts tie. Keep physical first-reference ordering. A future test would need larger real scoped reads or independently traced subtree demand before risking production locality. No claim about SQLite SQL throughput, allocated pack size, disk reads or retention.
