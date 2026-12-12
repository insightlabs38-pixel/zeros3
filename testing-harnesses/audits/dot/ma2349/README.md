# MA2349: compact transient live-root tags in the offload planner

Pinned DF82/83. Compute a root name only after the callback sees an eligible cold reference; keep its first distinct owner inline and allocate a set only when a second owner arrives. Retain the exact original digest key ordering, shared-after-64 behavior, metadata and verification checks. Dry-run only; no external writes.

Actual local stores made 192 distinct packs each. Sparse moved eight packs cold; broad/shared moved all. The ordered candidate IDs, membership digests and group boundaries matched across five arms; 420 timed plans matched exact summaries. The tested plans ended with one pack per group and zero multi-pack bundles, an explicit limitation. Precise ownership cap tests covered 0/1/2/64/65/128 roots and repeated references.

The combined variant used ~6% fewer allocations in the sparse case and ~11% fewer in broad/shared cold, but only ~1–2% fewer allocated bytes. CPU varied across both stock controls and no broad time win established. MA2351 uses actual grouped packs and explicit subset selections before any clean patch is selected. Reproduce with the pinned Go source via `bash ma2349/run.sh`; see raw native and paired outputs.
