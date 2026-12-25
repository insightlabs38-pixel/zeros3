# 382: Native snapshot bundle digest-order scatter extraction
Held independent actual DF151 within-bundle extraction-order idea, distinct from 367 topological ordering of separate delta bundle files. Exact current owner source 41fabe8c60e7769a411d3dde0321347790e42840. Actual native snapshot of128 files (authentic CLDR/ELF chunks with repeated file bodies), native fully checked full bundle in-place. Compare actual native file-order copyFile extraction (including whole-file digest verification) with one monotonic pass over native record payloads, exact requested native decoded record proof once per selected digest and bounded32 destination descriptors, scatter to ordered output locations. Scatter then re-reads each file in logical order to verify complete SHA. All actual output bytes exact, native source deep Verify pass; actual destination physical size identical in both arms.

| Selected files | File-order planned record bytes / backward steps | Actual sequential scatter source bytes | Copy versus scatter wall | Allocation |
|---|---:|---:|---:|---:|
|16|515,138 /12|1,106,991|11.15→10.74ms|3.74→2.91MB|
|128|4,427,964 /95|1,106,991|51.60→47.89ms|14.16→8.97MB|

Full extraction220 placements /55 distinct native records; output16.384MB actual physical, scatter192 destination opens with 32 descriptor budget. Subset sequential source reads *more* than planned file-specific reads; use sparse selected ranges for low coverage. Stock source figures are verified file-order native index placement schedule, not observed syscalls/cache misses; scatter actual monotonic input bytes measured. Local tmpfs timing not a seek-device benchmark.

No public native extractor replacement. Production must preserve complete snapshot path/catalog/permissions/sparse semantics and atomic export staging, paged manifests, bounded mapping spools, actual disk seek/write economics or true streaming parser, corruption recovery and selection policy. This establishes viable content-layer scatter and exact full proof with real inputs, not a general mount/export implementation.
