# MA3260: Verify repeated same-page hedges on the integrated owner

DF98 tests disjoint concurrent ranges and global hedge limits.
The current hedge is priced and launched per reader, so many
pollers at the same buried page may still issue identical range
GETs while the original read owns the page. Hold a real loopback
prefetch, concurrently request the same valid page, and count
actual hedge starts/bytes before releasing the owning request.
All 16 returned 4 KiB results must be exact, and all fills must
drain cleanly. No production change or timing claim. Only consider
sharing a hedge after showing duplication on this exact owner.
