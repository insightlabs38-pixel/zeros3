# MA2978 · Exact path classification cuts native loose discovery CPU

Separate from compact inventory rows. In the existing canonical
two-level shard walk, a valid lowercase digest name and its
two already-known directory components suffice to decide
canonical placement. Avoid generating two equal path strings;
use the old exact path comparison on a different chunk root.
Odd, nested and non-digest names keep their existing behavior.

20,000 real ext4 loose files, six interleaved pairs in each
lane, with stock and A/A. All 324 captures matched ordered
candidates and scan counts; DF92's real out-of-band, restart,
overflow and concurrent-publication oracles passed.

| Native lane | Scheduled CPU / elapsed | Full CPU / elapsed | A/A scheduled CPU / elapsed |
|---|---:|---:|---:|
| Quiet | 0.822× / 0.831× | 0.850× / 0.853× | 1.069× / 1.074× |
| Reclaim | 0.811× / 0.833× | 0.855× / 0.856× | 1.006× / 1.003× |

All six candidate pairs in each lane were lower on both
scheduled and full metrics. Sampled retained heap was flat.
This is the native discovery component, not end-to-end GC or
service latency; fresh file checks, byte verification and
retirement logic remain unchanged. MA2979 qualifies the clean
patch, and MA2980 tests a 112k scale holdout separately.
