# MA261 complete: bundle proof reuse misses the admission case

**NEGATIVE_WITH_EVIDENCE.** The bundle export planner and writer both read and verify referenced manifests. This ablation isolates the manifest reader only, preserving original schema/size checks and validation ordering for packed and direct file paths.

Seven rotating rounds, two encodings, four widths and four variants: old reader, factored proof with hash still present, proof reuse, and an old-reader A/A. Native byte and typed-result equality passed for all calls. Invalid direct fallback is rejected in every arm. Timed checks include typed comparisons, so the table does not claim end-to-end export effects.

| Rows | JSON proof / old | JSON A/A | Binary proof / old | Binary A/A |
|---:|---:|---:|---:|---:|
| 1 packed | 1.087× | 1.062× | 1.037× | 1.009× |
| 32 packed | 1.132× | 1.072× | .943× | .914× |
| 512 packed | .932× | .945× | .921× | .971× |
| 16,384 direct | .996× | .985× | 1.040× | 1.038× |

Neither broad speedup nor meaningful heap win is established. No selected source change. The lab uses unselected MA260 only as its proof producer. Keep full drift checks before and during streaming. Investigate avoiding unnecessary decoded representation or rebinding ownership before attempting to remove a second export pass.
