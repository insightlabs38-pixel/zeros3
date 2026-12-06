# LR149: Page-cut geometry changes physical snapshot metadata cost

**PROMISING for fresh or fully converted histories, not a live default.**
ZMP1's 4 KiB minimum keyed cut regularly puts a 4–5 KiB page into
two ext4 blocks. Test five cut policies and a duplicate stock arm,
holding ordered authenticated contents and reader fixed. Four full
2026 papers ground the page alignment, locality and lifetime controls.

198 native page trees: 33 history states per arm over six families,
with 1,583,748 byte/field-exact decoded rows. Physical measurements
sum st_blocks after syncing immutable page files. The two reserved
histories are actual Git-tree metadata and synthetic moving-width
rows. The [frozen gate](PLAN.md) compares retained blocks and reads.

| 7 KiB keyed minimum | Stock retained page blocks | Preview | Latest files read |
|---|---:|---:|---:|
| Git tree holdout | 921,600 B | 659,456 B (-28.4%) | 96 to 58 |
| Moving-width holdout | 6,225,920 B | 5,472,256 B (-12.1%) | 181 to 132 |

No training family grows; the 7 KiB keyed policy also reduces
retained training page blocks 17–29%. The 6 KiB + soft cutoff passes
the same gate and saves more on the wide case, but its extra forced
boundaries raise Git retained logical bytes 9.4% vs 1.2% at 7 KiB.
The smaller 3 KiB cut misses the native read-count gate.

**Migration reverses the result.** Simulate retaining the first half
under stock and writing the rest at 7 KiB: Git's union rises **52.0%**
and the stable history rises **70.0%** relative to all stock, even
though each separate physical result is attractive. Mixed values
are digest unions of physically measured files, not migration runs.
Do not switch live stores on the fresh-store result.

MA230 will validate native publication, byte-exact portable recovery,
and when existing GC actually frees old files. No change to readers
or production format is selected here. See [SOURCES.md](SOURCES.md)
and [REPRODUCE.md](REPRODUCE.md) for provenance and limits.
