# LR949: model snapshot leaf stability before changing boundaries

[Yucca December 2026 preprint §4.1, §6.3](https://arxiv.org/html/2612.14394v1#S4)
prices contiguous range metadata before/after copy-on-write
fragmentation; the fresh-file clone numbers cannot transfer to
content-addressed disk pages. [RASK FAST '26 §§4–5](https://www.usenix.org/system/files/fast26-zhao.pdf#page=6)
shows range-aware split/merge for adjacent updated spans, but its
leaf consistency model is not a snapshot authority. [Spongeblob's October
2026 design account](https://www.shayon.dev/post/2026/283/versioned-filesystem-for-disposable-sandboxes/)
distinguishes immutable roots, current lookup and later relocation
cost. Transfer the accounting discipline, not their numbers.

The pinned ZeroS3 tree already uses keyed HMAC cut points after a
target byte size, with explicit hard page limits. This model compares
simplified keyed cuts with fixed rank and fixed stable key fences.
It exactly decodes every version's sorted leaf rows under each
strategy; it omits production front coding, dictionaries, internal
tree pages, sync and allocated-block measurement. The displayed
block cost is 4 KiB rounding of retained synthetic leaf bodies.
Matched variants start with 88 visible leaves vs 87 keyed so a
page occupancy confound is not hidden in the default 4 KiB controls.

In 24 generations of early inserts, matched fixed rank writes
12.36 MB modeled new leaves vs 0.228 MB keyed and 0.264 MB
matched fence. Front deletions favor matched fence (0.072 MB)
over keyed (0.210 MB), while early inserts do not. On scattered
value edits keyed wrote 4.56 MB and matched fence 4.36 MB; the
difference is far smaller once visible leaf counts match. The
existing approach is already robust against rank drift in this
model. Do not replace it with the fixed-rank baseline or infer a
new default from one fence grid. If investigating durable fences,
measure repeated actual page emit, read, sync and extent counters
and occupancy/skew before changing stored boundary policy.

`python3 fences.py` prints unique leaves, incremental bytes,
rounded retained leaf bytes, final/total/peak visible leaves,
max body bytes, final rows and initial leaves.
