# MA1547: first native remote page-width comparison

One real ZeroS3-origin loopback replay per width per trace, using
ordinary signed ranges and authenticated pack indexes. Tests
compare 8, 16 and 32 KiB remote pages with default record proof
units untouched. 2,304 exact returned signed ranges, across all
cold and warm runs. Warm second passes used zero additional GETs.

| Cold trace | Stock 16 KiB | 8 KiB | 32 KiB |
|---|---:|---:|---:|
| Native scattered 4 KiB | 66 GET / 2,097,152 B | 72 / 1,712,128 | 57 / 2,424,832 |
| Raw scattered 4 KiB | 41 / 753,664 | 43 / 729,088 | 30 / 1,048,576 |
| Native adjacent 64 KiB | 58 / 2,392,064 | 64 / 2,351,104 | 53 / 2,392,064 |
| Raw adjacent 64 KiB | 54 / 2,375,680 | 54 / 2,367,488 | 37 / 2,413,720 |

Smaller pages can save 18% native sparse bytes but not comparable
raw bytes. One wide cold replay took longer at 8 KiB with almost
unchanged network bytes; single-loop timing is not enough to
assign a root cause. Keep 16 KiB while checking authentic release
pack holdouts, allocator/GET overhead, and both narrow/wide replay.
