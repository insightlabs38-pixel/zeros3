# MA188: Allocate pack-index scratch to fit small packs
**Selected as an allocation improvement, not a latency improvement.**
The shared pack-index worker starts at 8 KiB when the supplied row slice fits;
it keeps the original 256 KiB buffer for larger indexes and retains capacity
for the worker's lifetime. The count used for buffer sizing is not trusted for
acceptance. Both passes, total order, digest/CRC and record validation stay the same.

| Actual OpenStore, warm ext4 | P | Allocated MiB base → patch | Median ms base → patch |
|---|---:|---:|---:|
| 128 × 8 rows, independent repeat | 4 | 2.52 → 1.55 | 2.02 → 1.74 |
| 4,096 × 8, run-order controls b0/c0 | 2 | 9.86 → 9.38 | 38.95 → 37.32 |
| 4,096 × 8, run-order controls b1/c1 | 2 | 9.86 → 9.38 | 36.10 → 35.75 |
| 4,096 × 8, run-order controls b0/c0 | 4 | 10.36 → 9.39 | 26.47 → 25.36 |
| 4,096 × 8, run-order controls b1/c1 | 4 | 10.36 → 9.39 | 28.49 → 26.59 |
| 128 × 1,024 rows, independent repeat | 4 | 9.47 → 9.47 | 17.08 → 15.31 |

The first eight-sample 4,096-pack P2 trial was slower (31.36→35.03 ms),
and one P4 warm recheck was similarly slower. The 100-sample per P controlled
panel did not reproduce a regression. The large-row control uses the same
buffer and I/O in both builds; its latency varied across runs. After cache
advice the P4 dense-pack open was 213.9→211.3 ms with high timing variance.
Do not claim a speedup. Baseline order controls explain why allocation is a
stronger conclusion than wall time on this host.

Tests check exact worker rows around the 157/158 threshold and large→small
reuse plus native locator, pack and remote cases. See [reproduction](REPRODUCE.md).
