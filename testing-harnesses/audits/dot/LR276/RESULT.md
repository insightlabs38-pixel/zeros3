# LR276: whole-object hashing dominates the warm native maintenance fixture

**Complete. No integrity shortcut selected.** Two independent sealed release histories with the decoded chunk cache off, warm filesystem, one logical worker, unchanged native deep Verify. Both arms in both families accounted zero additional process read_bytes. Each trial checked 3 manifests and 189 curl / 15 Lua chunk references, with matching body checks outside the panels.

| Three-release fixture | Unprofiled trials | Process CPU reachability | Pack checks | Whole-object | Profile labeled whole / reachability |
|---|---:|---:|---:|---:|---:|
| curl | 31 | 28.6% | 13.6% | 57.0% | 61.75% / 28.42% |
| Lua | 500 | 33.9% | 4.8% | 58.1% | 45.45% / 34.27% |

CPU counter and sampled shares are not interchangeable. Profiled runs have different iteration counts, and 3.28% of curl / 8.39% of Lua samples were unlabeled. Still, whole-object is largest in both arms and both fixtures. The profiles contain 183 and 143 sample periods respectively. Hardware SHA-256 rounds dominate the top whole-object frames (0.78s of 1.13s labeled curl; 0.43 of 0.65s Lua). Memory zeroing remained visible (0.14 and 0.07s), with syscall time and GC smaller. Deep pack CPU was especially sensitive to sample/method on curl.

The whole-object phase deliberately re-reads and verifies every relevant chunk, then verifies order and body hash. The first proof cannot stand in for the second, and a correct single-chunk shortcut already exists. Next test: reuse storage for only the **freshly re-read** packed record, consumed immediately by the existing hashes. Keep fallback, block and original chunk/order validation; do not share borrowed bytes or elide freshness, and cap workers' live scratch. Test final error outcomes independently and provide positive allocation/CPU evidence, not just fewer operations. The profile does not cover large cache-miss stores, codec-heavy remote bodies, or multithreaded throughput.

[Phase counters](phase.log), [curl labels](curl.tags.txt), [Lua labels](lua.tags.txt), [curl top whole](curl.whole.top.txt), [Lua top whole](lua.whole.top.txt). Scope follows [LR274](../LR274/RESULT.md).
