# MA1878: Bound parity scratch and avoid hashing the entire pack body twice

Four-factor native comparison of stock, size-sized buffers, single-state
SHA-256, and both; three rotated repetitions on four exact sealed pack
sizes from Go 1.27 SSA source. All 48 sidecars and restored healthy pack
files matched independently computed complete SHA-256 digests, including
a footer crossing at 1 MiB + 17 bytes. Same format and checks.

| Pack | Sidecar bytes | Generation allocated MB | Restore allocated MB | Generation CPU ms |
|---|---:|---:|---:|---:|
| 32 KiB | 32,880 | 2.40→0.37 | 9.74→0.37 | 0.69→0.26 |
| 1 MiB + 17 B | 1,048,720 | 3.42→3.42 | 10.76→3.43 | 4.33→3.71 |
| 2.5 MiB | 1,048,752 | 3.43→3.42 | 10.77→4.99 | 9.21→7.57 |
| 9 MiB | 2,097,520 | 3.43→3.42 | 10.77→10.77 | 32.99→28.57 |

Medians of three repeats, stock to both. Logical file size and physical
format unchanged. Allocation is cumulative total, not peak or file I/O.
CPU is exploratory (especially at 32 KiB); the sizing effect is direct.
