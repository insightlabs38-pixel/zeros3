# MA312: A new page in the same object is not reuse evidence

**Neither identity policy selected.** Real persistent-cache cohorts with
objects of 1–12 contiguous slots. Compare existing eviction against the
MA311 16/16 confidence threshold keyed by object, or by object and page.
All hits match their object and slot bytes; policies preserve CRC and read
checks. 30 cohorts in total.

| 32 MiB lane | Incumbent misses | Object evidence | Slot evidence |
|---|---:|---:|---:|
| Same resident objects | 0 | 0 | 0 |
| Disjoint recurrent | 7,068 | 2,174 | 3,545 |
| One new scan, then old returns | 1,774 | 3,534 | 1,774 |
| Half-overlap recurring | 6,181 | 1,681 | 2,870 |
| Two mostly-new waves, then old returns | 3,505 | 3,141 | 4,887 |

In the one-pass scan the object-key arm emits 1,454 pressure flags in the
first wave; slot-key emits none. Object-only evidence rewards sequential
requests to different pages. Slot-key fixes that failure and halves misses
on persistent shift, but 4,887 vs 3,505 misses in the delayed return
(also 1,188 vs 882 at 8 MiB) is too large a generality failure.

The first two waves can be identical in a real shift and a delayed scan;
observation alone cannot reveal the next wave. Price irreversible inherited
evictions rather than tuning only on the positive workloads. No default.
