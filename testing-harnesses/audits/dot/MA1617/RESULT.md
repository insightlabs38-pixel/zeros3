# MA1617: combined multipart pagination with guarded flat top-page selection

Use [this patch](multipart-pagination-df7374.patch) on base
`6a060cad098a2347326645d02fff33bf072a0d93`
(engine blob `e3eadf8b8ed222f4d2b3266d65b42f0be0ab11c5`)
instead of stacking it with [MA1612](../MA1612/RESULT.md).
All MA1612 changes remain. A flat upload listing keeps its
earliest rows plus one sentinel in the existing snapshot when
eligible rows exceed eight times the page size. It then sorts
that prefix. Grouped and close-sized pages keep the complete
sort. There is no new stored index or cache.

On [MA1615](../MA1615/RESULT.md)'s held-out metadata fixture, the
8x guard cut median CPU 52% on the first full page, 76% on the
first tiny page and 45% on a same-key cursor, relative to MA1612.
No whole HTTP p95 claim. At real reopen, the clean patch served
all 420 uploads in 25 exact signed pages and preserved 7 signed
pages over 2,201 stored parts in each normal/race mode. Grouping,
Unicode, markers and replacement controls also passed.
Eleven normal/ten race, both Linux builds, zero-fuzz application
and current producer source seal, digest table unchanged.
