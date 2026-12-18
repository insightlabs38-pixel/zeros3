# Reuse the namespace base cursor on forward seeks

When grouped object LIST seeks past a directory, start at the same table page and restart offset as before, using the existing iterator object and its owned key scratch. Keep page lookup, cache touches, CRC validation, layer order, eight-fold seek threshold, and the pending read-error guard unchanged. The cursor-pointer regression test ensures this is real reuse, not a different traversal.

On a real reopened ext4 namespace with persisted rows plus a mutated overlay, four serial stock/reset/stock brackets showed:
- Full 12-member groups: **74.09 → 65.93 µs**, **16,520 → 5,712 B/op**, three of four wins against both flanks.
- Full 32-member groups: **16,416 → 5,664 B/op**, with noisy timing and no both-flank wins.
- Full 1,024-member groups: **10.47 → 8.55 µs**, **2,472 → 1,064 B/op**, three of four wins. Full 256-member groups allocated **6,864 → 2,640 B/op** but the median rose 3%; this is not a universal latency improvement.

In separate exact controls, same-page/ahead shortcuts saved memory at medium fanout but slowed some larger groups, and compact overlay iterators saved only 8 B/op with live overlays. Both are held. Fresh-process page-load counters were already zero after opening these fixtures; no claim about disk-cold behavior or reduced page reads.

The native carry matched 10 grouped and 18 general object LIST signed XML bodies normally and under race, kept the induced pending-read error regression, passed focused checks and both Linux builds, and replayed exactly from DF124. Combined qualification remains the earlier LIST milestone.

[Fixture and benchmark](grouped-seek/probe_test.go.txt) · [reset-only summary](grouped-seek/reset-summary.txt) · [raw reset brackets](grouped-seek/reset.log) · [held page/overlay screen](grouped-seek/other-seek-arms.txt) · [held layer experiment](grouped-seek/layer-summary.txt) · [signed output hashes](grouped-seek/signed.sha256).
