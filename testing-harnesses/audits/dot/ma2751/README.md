# MA2751: encode the same group seal in one allocation

600 exact-byte cases compared the extracted original encoder
with a fused header/payload/CRC/trailer writer, including empty
groups, variable widths and offsets above 32 bits.

| Entries | Original → fused allocation | Median isolated time |
|---|---:|---:|
| 12 | 2,680 B → 512 B | 1.18 → 0.29 µs |
| 256 | 68.5 KB → 10.2 KB | 20.3 → 3.9 µs |
| 8,192 | 2.26 MB → 344 KB | 0.993 → 0.142 ms |
| 32,768 | 9.52 MB → 1.35 MB | 4.19 → 0.542 ms |

At 8K, 28 allocations become one. The isolated test does not
measure storage latency or an engine's sealing path. MA2756
moves the candidate under the actual group writer and checks
every persisted group and reopened record.
