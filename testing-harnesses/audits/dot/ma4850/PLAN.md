# MA4850: reuse decoded pages in a cold *decoded* catalog only

Exercise LR1174 on physical shared/spread page trees without reusing any
page integrity check. Preserve current per-snapshot page reads and SHA,
full portable identity and descriptor validation, branch bounds/counts,
callbacks, key order, and rejection precedence. Look up an immutable
decoded page only after its fresh byte digest matches. Cache one scan
only. Bound 256 remembered exact digests and 1 MiB estimated decoded
state; a rotating/direct-mapped first-seen hint must never decide validity.

Clear decoded descriptor memos before each signed list. Disk cache is
not cold. Compare duplicate rotated controls on 16 snapshots with
1,024 rows each and truly shared or disjoint pages. Record page reads
and redecodes, allocations and timings. An explicit local control
changes a previously seen page before a later descriptor validation;
both arms must refuse rather than treat a cached parse as current
bytes. Warm lists and non-catalog callers should retain exact behavior.
