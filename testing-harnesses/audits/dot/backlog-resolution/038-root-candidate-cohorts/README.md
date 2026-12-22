# Generation-local forced-root cohorts for long histories (MA48 follow-through)

**Accepted.** Pinned DF127 `16e2c0091e15e3f84b175f8d3c3f247f2bf6212c`. Independent from 036's legacy migrator score-one bound. In the global optimizer, DF34's forced newest base was discovered by rescanning its whole by-key history for every eligible target. The root predicate (newest, sketch present, size at most the existing whole-codec bound) is stable once the eligible sketch pass completes. For histories that reach 64 entries, record their existing key during that pass, then derive the filtered root list once in original order. No second scan of the entire by-key map, short histories retain stock behavior, and the original per-candidate guard and duplicate/ordering checks remain. No change to which bases are admitted, or to newest/oldest policy.

The native oracle covers short threshold edges, one/multiple/no roots, duplicate entries, unsketched roots and many-short-key controls, including a shortlist that already contains the root. On actual source-file history workloads (100 distinct regions of one key, 100 nearby versions, and 25 four-version keys), native optimizer discovery and complete planned-state SHA256 digests match stock exactly. Distinct case offered 99 forced roots, nearby case 0, many-short 73; node and option counts identical. Four ordinary and four outer-retire focused regressions (root oracle, DF34 root semantics, DF53 predicted trials and DF109 executable candidates) passed.

Three corrected rotated kernel runs include one cohort construction and up to 1,000 native root queries per iteration. Medians:

| history | stock ns/op | cohort ns/op | allocated B/op stock → cohort |
|---|---:|---:|---:|
| 1k, one root | 1,145,560 | 73,735 | 7,992 → 8,400 |
| 10k, one root | 13,522,488 | 101,703 | 8,000 → 8,408 |
| 100k, one root | 618,779,896 | 597,955 | 8,000 → 8,408 |
| 100k, no root | 308,298,541 | 479,273 | 0 → 400 |
| 100k, many four-version keys | 77,727 | 65,116 | 6,000 → 6,000 |

These are scoped native root lookups, not overall optimize speedups. Short control timings varied (16 mixed-short 827→942ns; 1k many-short 58.3→64.4µs) with identical allocations. The original lab adapter scanned the entire by-key map to find long histories, unlike production which tracks the threshold during append; its raw comparison is preserved but not used for reported metrics. Corrected adapter uses the exact append-threshold cohort list. Native focused root check used the initial equivalent test oracle; the corrected standalone version also passed both arms. Actual native optimizer observed matching discovery and planned-state output, not consistent whole-pass latency improvement, and no such claim is made. 

Reproduce from the pinned engine with changes.patch and the included focused test. For stock kernel comparison, use the test fixture with code/baseline-adapter.go.txt (save as Go test file); for actual optimizer confirmation use code/zeros3_backlog_root_cands_native_test.go with ZEROS3_BACKLOG_HISTORY_SOURCE pointing to the exact source input. See raw/replay.txt for independent engine identity. No full gate.
