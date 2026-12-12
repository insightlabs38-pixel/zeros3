# MA1971: Qualify detaching heavily deduplicated bundle inventories

When an owned, valid snapshot plan has at least 65,536 slots
and at most one quarter remain unique, place
the exact ordered digest and length pairs in a right-sized
array. The generic in-place sort's contract does not change.
This helps base-plus-target workflows release the larger
backing data between planning and exporting.

[MA1966](../MA1966/) measured 37.75→2.36 MB live Go heap
for two 16× repeated plans after collection. Copying a smaller
array adds some cumulative allocation. This is not peak RSS
or physical disk reduction.

Eight focused tests, seven race checks, and both Linux builds
passed. Valid full and delta export/import semantics remain
exact; arm64 was cross-compiled. Zero-fuzz application and
original producer sums are recorded.
