# MA1317 production-budget durable comparison

On the same checkpointed fixture, all 18 independent store copies
(768 objects, 34,560 selected versions, six frames at the production
256 KiB target) wrote the exact same journal bytes and reopened with
identical surviving histories and current object contents. Each group
contains four timing runs plus two GC-at-first-frame calibrations.
The control loops, mutation ordering, and durability remained the same.

| Encoding variant | Apply median, ms | Apply median allocation, bytes | Added live heap at first frame, bytes |
|---|---:|---:|---:|
| Prebuild all owned frames | 40.40 | 38,014,968 | 1,888,048 |
| Stream owned Marshal frames | 41.91 | 38,608,960 | 724,592 |
| Stream, reuse one borrowed Encoder buffer | 38.30 | 38,039,500 | 724,640 |

The borrowed variant retained about 1.16 MB less at the first frame
than prebuilding, essentially tied with owned streaming. It was faster
in 2/4 timing pairs against prebuilding and 3/4 against owned streaming;
allocation improved in just 2/4 pairs versus each. The isolated
MA1316 allocation gain does not carry through as a reliable whole-apply
gain. Keep the tested work as an optional first-frame memory reduction,
without claiming an end-to-end speedup or changing the default.
