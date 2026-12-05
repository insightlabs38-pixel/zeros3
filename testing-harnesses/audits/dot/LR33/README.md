# LR33 exact history-candidate pruning
**EFFECTIVE for long-history candidate ranking; density guard qualified.** Nothing changes persisted scores, plan economics, storage formats, or service defaults. Pinned DF39 and exact MA48 reference; patches and source hashes are preserved.

Read five full primary papers (74 pages): the original threshold proof, two 2025 studies, and two 2026 preprints including November's abc index. The evidence supports exact stopping with tie handling, not a universal win. The local proof accounts for all sketch and indexed contributions before dropping any history-only row. See SOURCES.md and METHOD.md.

| Local ranking fixture (k=8) | MA48 reference µs → LR33 µs | Allocated B/op |
|---|---:|---:|
| 17 versions, one feature | 3.1 → 3.6 | 1,864 → 1,864 |
| 512 versions, one feature | 28.1 → 11.3 | 18,536 → 4,520 |
| 512 versions, dense features | 53.7 → 53.2 | 18,536 → 18,536 |
| 1,024 versions, dense features | 88.8 → 86.6 | 37,008 → 37,008 |
| 8,192 versions, dense features | 798.2 → 228.3 | 295,616 → 72,216 |
| 65,536 versions, dense features | 13,510.6 → 296.6 | 2,364,608 → 72,216 |
| 65,536 versions, no feature hits | 12,176.8 → 20.1 | 2,364,608 → 64 |
| 65,536 versions, long ineligible tail | 7,984.9 → 36.2 | 2,364,608 → 2,408 |
| 65,536 versions, no eligible bases | 6,713.9 → 1,648.0 | 2,364,544 → 4,456 |

Three alternated one-P paired repetitions for the final matrix. Initial frozen experiments exposed a regression: pruning a dense 512-history lookup cost roughly 2× the reference and nearly doubled its allocation. The final contribution budget refuses that shape and keeps the exact old scorer. Sorting score positions for the merge did not rescue it. A strictly greater score-one bound independently avoids walking a long excluded suffix when enough better bases are already known. A focused small-history rerun measured 3.03 to 3.10 µs at 17 versions with unchanged allocation; explicitly bypassing the empty indexed map gave 3.23 µs and was not retained. An append-witness variant removes repeated validation but isn't selected because its append-path cost and state have not earned adoption.

Qualification: 2,484 queries and 1,522,034 emitted positions matched the independent score oracle (including full-sort and nil controls), with malformed ordering and eligibility boundaries. Three minimal counterexamples reject weakened tie, membership, and uniqueness conditions. Two native 518-version histories were built by PUT, snapshot publication, reopen, and indexed planning on Lua and nginx contents. All eight plan receipts matched MA48 with/without the index at k=2/8. The separate real index tie/failure test checks actual score contributions and fallback. Existing index scope/alias/prior-generation and group lifecycle, focused race, and standalone build passed.

The table isolates candidate ranking in memory. Native cases establish plan equivalence, not end-to-end throughput or storage gains. Before promoting, measure how often real retained histories are long and sparse enough to qualify, and rerun on an independent host.
