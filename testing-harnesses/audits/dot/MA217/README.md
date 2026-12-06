# MA217: Shared tag sectors recover sparse disk-cache capacity

**PROMISING, preserve native preview.** Pack the unchanged per-page
tags in 4 KiB sectors and align the cache data pages. One 512-slot tag
sector is cheaper than an extra physical block for many separate 16 KiB
pages. This is disposable cache only; authenticated reads and remote
pack wire formats are unchanged. Keep MA216 as selected.

| Exact ext4 fixture | Inline physical | Grouped 512 |
|---|---:|---:|
| 481 scattered pages (one is short) | 9,752,576 B | 7,942,144 B |
| 481 strided pages | 9,846,784 B | 7,913,472 B |
| 257 in a few groups | 4,730,880 B | 4,210,688 B |
| Dense 257 pages | 4,206,592 B | 4,206,592 B |
| One page per group | 319,488 B | 319,488 B |

Native cache after reopening with a 6 MiB cap: median **308 → 378**
of 480 requested pages remained valid (22.7% more), under the
same cap. At 16 MiB all 480 were present, with physical bytes
9,707,520 → 7,942,144 (18.2% less). Each native regular restart served
149 disk hits and zero GETs in all tested policies.

Standalone 240 format/fixture runs, 1,399,200 hit/miss checks.
Another 1,179,648 exact native window probes: tag-first is much
faster when nearly all slots are holes but makes hits perform two
reads. The streak rule retains inline hits after each successful
read, but one near-full window cohort was 1.08× baseline. Neither is
selected. First pilot mistakenly calculated CRC for absent stock tags;
all reported performance uses the corrected magic-first incumbent.

Native race tests verify physical admission bound, restart bytes, a
short tail, marker/data invalidation and exact neighboring slots, and
overlapping immutable put/get/drop. Four official dense/range/restart/
eviction tests passed for all three modes. No direct SSD write or
power-loss measurement. Grouped doubles writes per filled slot and has
a new cache identity, so old cache contents cannot be reused directly.
A long hot/cold rotation measuring write volume and old-cache eviction
is required before promotion. The F12 logical-byte assertion mismatch
from LR142 remains unrelated and unfixed.

[Reproduce](REPRODUCE.md) · [Signed and race receipts](raw/)
