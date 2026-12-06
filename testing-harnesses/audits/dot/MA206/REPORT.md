# MA206 complete: fewer plan-cache key/path and inventory allocations

Exact low-level previews: use the SHA output buffer directly; assemble the
ASCII kind/key pathname once (non-ASCII kinds retain the old path); avoid
the first of two directory sorts; reuse scan-entry capacity and clear old
filenames if the inventory shrinks. Sorted recency/name ties, stale staging
removal, cache format and key bytes are unchanged.

**Isolated:** key+path allocated **336.75→240.75 B**, 5.01→3.01 allocs
with exact receipts for all 256 kind bytes including non-ASCII. Repeated
16,384-file ext4 scan on the grouped controls: **63.90/62.74→46.93 ms**
and **16.26→11.69 MB allocated**. Scan without reuse showed the sort-only
effect; scan reuse reduced metadata transfer into fresh arrays. The
2,048-file results were smaller.

**Native optimizer (identical graphs):** warm 4,096-old-file case
15.52/14.68→15.41 ms; cold 4,096 case 182.08/185.54→187.64 ms with modest
allocation reduction. Cold 16,384 old-file case 294.22/292.61→286.05 ms
and about 5 MiB less allocation. The warm/cold native suite used real
persisted active entries and synthetic old files only for inventory
pressure. The phase gain is not a reliable general end-to-end win.

**Decision:** tested preview only. This body also rebinds seven producer
identities under DF45's exact guard. Avoid an extra full cache rebuild for a
small workload-dependent improvement. Consider the patch when integrating
MA205 or if inventory profiling independently justifies it.

DF45 guard/admission, DF24 corrupt-cache/restart/eviction and DF28 scoped
retention plus native scan tie/shrink/staging edges all passed under race
(76.391 s). Standalone, single-file vet and exact reapplication passed.

Rebased preview SHA-256: `b423400b3d86cb67d76a6eb5fecf4ebfed952aa3087cd8b145b1c751dc490603`. MA205 remains selected.
