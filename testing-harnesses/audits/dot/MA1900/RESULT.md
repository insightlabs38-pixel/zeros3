# MA1900: MA55 streaming still wins the larger tombstone reads on DF79

Applied the exact [MA55](../MA55/) DF39 tombstone hunk at zero fuzz to
DF79. Four rotated repeats, native files and identical ordered IDs.
Dual sizing is the independent MA1899 implementation. Numbers are
per loader call including the common equality check, not rebuild cost.

| IDs | Stock / dual sizing / MA55 16 KiB / 64 KiB allocations |
|---|---:|
| 32 | 1,592 / 1,472 / 1,097 / 1,097 B |
| 4,096 | 88,376 / 35,856 / 33,609 / 33,610 B |
| 131,072 | 3.59 / 1.06 / 0.54 / 0.59 MB |
| 524,288 | 15.28 / 4.20 / 2.11 / 2.16 MB |

At 524,288 IDs, median CPU was 14.58 / 4.75 / 3.39 / 2.97 ms.
At 4,096 IDs, both streaming tiles were near dual sizing. Prefer the
established 16 KiB scratch as the compact variant; the 64 KiB tradeoff
is retained for larger deployments. Actual index refresh and replay
qualification is separate; no recommendation to change formats.
