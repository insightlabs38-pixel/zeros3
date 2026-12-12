# MA1889: Qualified private serial scratch for authority-body Verify

Pinned DF79 engine Git blob `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`.
Only the serial Verify authority pass reuses output scratch, bounded
by the existing 256 KiB read unit and grown only when needed. Each body
still gets an independent uncached scan context, and its complete bytes
are read, counted and hashed; ordering and format are unchanged.

[MA1887](../MA1887/) isolates allocations: 14.57→9.94 MB for 20 small
authority bodies and 37.52→33.57 MB for 16 wide ones. Not a total Verify
claim. Qualified four focused tests and three matching race tests,
including 108 exact signed ranges per build and the authority lifecycle
and blocked relayout cases. Clean zero-fuzz patch receipt and both Linux
builds are adjacent. Parallelism is intentionally out of this patch.
