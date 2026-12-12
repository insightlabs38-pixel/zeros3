# LR640: project exact read-index entries from the bytes already kept

A read index is immutable and sorted by record offset. Instead
of storing one Go slice header plus offset and kind per row,
retain the immutable validated wire blob and a compact array
of payload starts. Decode the selected offset and kind on exact
lookup. No stored-format change. Prototype uses uint32 starts
for these small fixtures; a clean implementation must not add
a new rejection limit to otherwise valid large indexes.

| Actual wire index | Rows | Estimated representation, stock → projection |
| --- | ---: | ---: |
| 3,216-byte raw | 18 | 3,984 → 3,336 B |
| 1,792-byte raw | 11 | 2,280 → 1,884 B |
| 44,240-byte blocked | 61 | 46,728 → 44,532 B |

Exact hits, misses and returned contents matched after complete
layout validation. In these isolated paired batches, parsing
allocated 74–89% less, and lookup CPU was lower. Reported
footprints are Go type plus backing array/blob estimates,
not process RSS and not the full LRU node charge.

[RASK, FAST 2026](https://www.usenix.org/system/files/fast26-zhao.pdf)
compresses the indexing granularity of a mutable block store;
its overlap and update mechanisms are not needed here.
[DeltaSort, SEA 2026](https://drops.dagstuhl.de/storage/00lipics/lipics-vol371-sea2026/html/LIPIcs.SEA.2026.18/LIPIcs.SEA.2026.18.html)
motivates comparing contiguous arrays to pointer-rich metadata,
but the experiment is a read-only projection, not incremental sorting.
[DMTree, FAST 2026](https://www.usenix.org/system/files/fast26-wei.pdf)
separates precise location from data transfer in a different
distributed setting. Our test narrows that analogy to whether
the wire metadata itself can serve repeated exact lookups.

Reproduce on the pinned DF79 Go package with lr640_test.go
and go test -short -v -run '^TestLR640ExactWireProjectionForColdIndexes$' -count=1 .
