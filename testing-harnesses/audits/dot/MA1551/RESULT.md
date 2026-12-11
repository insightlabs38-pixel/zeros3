# MA1551: avoid full-span table work in remote prefetch planning

Production prefetch planning asked the read index for span geometry
even when it already knew it would prefetch a complete record.
The candidate checks for a partial chunk first. Separately, fold
successive overlapping/touching intervals before the normal merge.
Neither bypasses demand decoding or a verification step.

Native shadow at the real manifest-reader entry point. Source:
nginx release tar and independently repeated native content. All
64 rows preserve the exact merged byte intervals and next-window
marks. No prefetch traffic is issued by the timed shadow.

| Wide fixture (512 plans each) | Stock | Both candidates |
|---|---:|---:|
| nginx parsed span lookups / intervals per first window | 16,384 / 32 | 0 / 1 |
| nginx allocated bytes | 12,214,264 | 9,920,512 |
| Repeated data parsed lookups / intervals | 22,016 / 43 | 0 / 1 |
| Repeated data allocated bytes | 15,908,960 | 13,164,544 |

Median paired wide plan wall ratios .73/.79; narrow main paths
still parse the same tables and allocate the same bytes. Timing
there varied. Removing unused queries can change sidecar cache
recency, not verification. Clean signed and race qualification is
separate from this shadow.
