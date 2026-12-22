# Whole-read cost: exact idempotent leaf overlap study (DF84)

DF84 identified whole pricing as a large cost and warned that merging COPY intervals changes the order of floating replay charges. This candidate is narrower: only whole-read adjacent forward/overlapping source spans on the same selected leaf, with no replay, structured/wrapper/splice, nested copies/dictionary/codec-segment or compiled CPU effects. All touches have the same depth and physical marks are idempotent; source-span union preserves first-seen unit order and block mask union. No float change intended. Sparse paths unchanged. The broader coalescing of replay-bearing nodes is not implemented; no new plan producer/default adopted.

Actual native optimizer fixtures: three pinned complete `zeros3.go` revisions, ordinary mixed profile, initial and warm optimize; separately 24 families of evolving 192 KiB text, initial/reclaimed/warm/append/quiet. Exact source file hashes in `raw/corpus.sha256`; get each with `git show <pin>:zeros3.go`. Instrumented separate trace on source: 152,145 whole visits, 2,004 merged calls; family lifecycle: 290,255 whole visits, 3,963 merged calls. Only ~1.3% of prior visits eliminated, not broad removal of historical DF84 bottleneck.

Uninstrumented actual production-code ablation, three rotated comparisons, exact plan digests/work/applied/deferred and readback/deep Verify in every arm and phase. Median elapsed ms:

| Stage | Stock | Leaf overlap |
|---|---:|---:|
| Source initial | 592 | 902 |
| Source warm | 110 | 115 |
| 24 families initial | 1258 | 1027 |
| 24 families warm | 477 | 896 |
| 24 families append | 151 | 167 |
| 24 families quiet | 80 | 68 |

Large timing variance and limited native opportunity, no consistency across phases. **Held**, not an accepted patch and no general throughput or proof of all price-model shapes. Keep full producer behavior stock. The narrower operation is mathematically promising on long monotonic overlapping leaf runs only if actual traces show substantial repeated work; run the independent randomized DF95 float-bit oracle before any native acceptance. For replay-bearing whole aggregation, exact byte-count pricing implies new producer semantics and needs separate plan-level qualification, not an opportunistic rewrite.

Reproduction: copy the three lab files into exact DF125 root and compile `go test -c -tags backloglab -o whole.test zeros3.go zeros3_backlog_io_lab_test.go zeros3_backlog_cache_budget_lab_test.go zeros3_backlog_whole_source_lab_test.go`. Set `ZEROS3_BACKLOG_WHOLE_CORPUS` to directory containing pinned `<sha>.go.txt` from the raw manifest, run `./whole.test -test.run '^TestBacklogWholeCostSource$' -test.v`; for family run `ZEROS3_BACKLOG_BUDGET_FAMILIES=24 ZEROS3_BACKLOG_BUDGET_RECLAIM=1 ./whole.test -test.run '^TestBacklogPlanBudgetEconomics$' -test.v`. For candidate apply `code/leaf-overlap.held.patch`; for separate instrumentation apply trace patch and use corresponding trace-test files. All raw receipts retained, no full gate or native acceptance.
