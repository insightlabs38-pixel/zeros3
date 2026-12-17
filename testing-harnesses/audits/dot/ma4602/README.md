# MA4602: directory-sync holdout on actual ext4 and tmpfs

Eight alternating same-process ordinary rounds, all fsync targets
and their lexical order matched before timing (and under race).
The recorded workspace mount is ext4 and the temporary mount is
tmpfs. Ext4 median per isolated directory walk:

| Layout | Stock -> candidate wall | Stock -> candidate allocations | Paired latency wins |
| --- | ---: | ---: | ---: |
| 23 files, 5 dirs | 41 -> 35.5 us | 10.0 -> 5.4 KB | 5/8 |
| 300 files, 257 dirs | 1.81 -> 1.40 ms | 241 -> 160 KB | 7/8 |
| 8,192 files, 5 dirs | 9.81 -> 3.20 ms | 2.07 -> 0.95 MB | 8/8 |

Tmpfs also cut allocation in all three controls. These are populated
fixture directories, and only the final walk is timed: no whole
packed-store restore latency, fsync elision or power-loss claim.
The clean exact patch is MA4580; the bundle is MA4590.
