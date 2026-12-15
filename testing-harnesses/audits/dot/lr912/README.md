# LR912: rotated signed CDC controls on exact DF103

Six adjacent stock/direct pairs on seven fresh-store input
shapes. Three pairs for each ordering. All **84 ordinary and
seven race** signed readbacks, chunk digests and physical file
footprints matched. The 556,440 B SQLite gzip is deliberately
below the 2 MiB pipeline gate; the other six exercised it.

| Pipeline input | Stock median PUT | Direct median PUT | Direct wins / 6 | Gate hits per direct |
|---|---:|---:|---:|---:|
| OpenWrt ext4 raw | 287.55 ms | 248.34 ms | 4 | 127 |
| OpenWrt SquashFS raw | 267.30 ms | 220.04 ms | 5 | 144 |
| Constructed SQLite dense | 29.47 ms | 29.98 ms | 2 | 1 |
| Constructed SQLite sparse | 23.84 ms | 24.26 ms | 3 | 10 |

The SQLite input comes from 1,600 real CMake files; its
constructed sparse variant retains 400 rows and 1,686 free
pages. It did not inherit the raw OS gains. OpenWrt outliers
went both ways, as did inert gzip controls. No default:
[LR914](../lr914/PLAN.md) counts process CPU using the exact
binaries, separately from the internal PUT wall timer.
[Raw paired summary](raw/summary.log)
