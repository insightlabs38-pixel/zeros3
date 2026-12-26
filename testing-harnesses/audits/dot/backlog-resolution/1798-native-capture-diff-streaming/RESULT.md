Accepted same already-qualified #358 lineage, not another independent patch. Exact input 089972f154cd5b417731732dc3760745eceb7589, final 2a43bb0fb281c5435c1491c32aec53a75be5292b, SHA256 904625804e5d50d7f08ffaada4f34007e37bdda38cd6d3a23ed2e324fad61dee. All native normal/race/producer/exact replay pass including prior digest-slab tests. Full native CaptureDiff compares exact result, per-page limits, materialized legacy, pinned catalog, mixed and live-side roots; verified body/deep. Median normal wall ms/alloc MB across two rotations × three limits:
|Rows/mode|stock ms|stream ms|stock MB|stream MB|
|---|---:|---:|---:|---:|
|4096 equal|15.405|10.743|10.798|4.521|
|4096 catalog|11.894|7.883|10.814|4.544|
|4096 mixed|29.815|16.618|13.251|7.790|
|4096 reverse|26.046|14.803|13.261|7.801|
|4096 now|13.020|11.135|8.060|4.994|
|16384 equal|62.074|39.326|42.655|17.503|
|16384 catalog|67.968|37.871|42.677|17.527|
|16384 mixed|81.923|65.007|50.761|28.668|
|16384 reverse|79.183|67.108|50.769|28.683|
|16384 now|39.168|40.768|30.468|17.966|
Actual complete native operation, not just cursor kernel: 40–59% fewer allocations across all arms; 16k current-side wall slightly worse, explicit limitation. No format or default change beyond internal selection for CaptureDiff, no combined qualification.
