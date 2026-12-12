# MA2414: interaction and measured clean paths for multipart listing

Combine only independently qualified MA2410 bounded part pages and MA2411 upload cursor filtering. Reapply the same stamped final patch, replay both exact matrices and real signed list/overwrite/restart/concurrency invariants, then run race and both builds. The paired selector benchmarks compare the clean paths directly to the untouched stock methods (same roster shape and API-level paging controls); they are not HTTP or concurrent writer latency. Excludes the speculative first-page selection and ETag work.


## Result

Producer-stamped engine 57d59cceb3bb53056cca8fc022f7eace7156b657 on integrated DF84/85. Exact patch replay, thirteen focused checks, five race checks and both CGO-free Linux builds passed. This includes actual signed cursor, group, restart and replacement paths, the 1,200-upload traversal, and concurrent part publication.

Five-sample method medians on the combined qualified code (not HTTP):
- 32 of 10,000 dense parts: 642 µs / 82,176 B→0.66 µs / 256 B. Late 1,000-entry page: 193 µs→21.3 µs; full traversal 811→360 µs and half the allocated bytes.
- Sparse 128-part case 2.06→1.47 µs and 1,152→128 B; tiny roster kept the same two allocations and approximately the same time.
- 65,536-entry upload roster, flat late page: 30.5→3.55 ms and 2.79 MB→90.3 KB. Grouped late: 30.6→5.58 ms and 2.78 MB→425 KB. The first page still sorts every retained tuple, so this does not select a new first-page policy.

The benchmark log is gzip plus Base64; decode it with base64 -d raw/pair-bench.log.gz.b64 | gzip -dc, verify raw/pair-bench.sha256, then use analyze.py. These measurements contain no scheduled foreground-writer or WAN latency claims.
