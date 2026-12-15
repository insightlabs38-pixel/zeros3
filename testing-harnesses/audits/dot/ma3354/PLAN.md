# MA3354: reprice ordered prune planning after compaction

MA3347's ordinary overlay trial removed a full namespace map
and sort. Compare three arms on a real published namespace
table after reopen: incumbent, the already-qualified MA3345
fully-protected rows shortcut alone, and the ordered planner.
Compare fully protected, two selections per key, and dense.
Native bytes/order must match. Hold a pre-existing view across
a concurrent write and generation swap, race-checking exact
old and newly visible history. No production patch yet.

A fourth [MA3355](../ma3355/PLAN.md) arm tests counting
protected on-disk rows by the existing fully checked
structure walk, without materializing typed entries.
