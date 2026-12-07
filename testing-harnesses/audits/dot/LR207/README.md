# LR207: exact incremental sparse-postings rebuild

**Complete, prototype only.** [DeltaSort, SEA 2026](https://drops.dagstuhl.de/storage/00lipics/lipics-vol371-sea2026/html/LIPIcs.SEA.2026.18/LIPIcs.SEA.2026.18.html) separates known-update sorting from blind resorting. This is an extract/sort/merge adaptation, not its in-place DeltaSort algorithm: stream old valid postings, sort additions and merge into the exact ZeroS3 directory/parallel arrays. [2026 cross-engine pruning study](https://arxiv.org/html/2608.16309v1) reports strong bandwidth effects but evaluates retrieval metrics that can hide a different shortlist; this test preserves every posting and ordinal, not just final hit rate. [Sonic, September 2026](https://www.mdpi.com/2073-431x/15/9/607) likewise motivates bounded candidate costs, but changes which candidates can win. This study changes no scoring or candidate policy.

Existing node position matters: the production popularity cap selects the first valid postings. Require strictly increasing remaps for retained nodes, compare levels and exact feature arrays, and fall back to rebuild on reordering or changed feature metadata. Real native graphs after six object adds mapped monotonically in one fixture (17,612 → 19,848 postings); every array and directory value matched.

| 1M postings, unskewed, medians | Rebuild ms | Merge ms |
|---|---:|---:|
| No changed rows | 30.64 | 7.47 |
| 0.5% changed | 31.84 | 13.45 |
| 5% changed | 38.51 | 24.37 |
| 20% changed | 31.18 | 51.18 |
| 80% changed | 34.29 | 167.02 |

Allocation volume at 0.5% was 30.12 → 13.15 MB. The cached old index must remain resident and is excluded from those B/op totals. Directory, mapping acquisition from object identities, persisted keys and release of old generations need to be designed together. Shuffled order can force a full rebuild, and high churn already invalidates a default streaming merge. Compare a 0–5% gate against the optimized full rebuild, include real enumerate/remap costs and independently verify memory high-water before retaining an old index in production.

Reproduce on MA382 overlay: `go test -run '^TestLR207' -count=1 -v` and `go test -run '^$' -bench '^BenchmarkLR207$' -count=3 -benchtime=100ms`. Native test plus synthetic churn and skew; single cloud host.
