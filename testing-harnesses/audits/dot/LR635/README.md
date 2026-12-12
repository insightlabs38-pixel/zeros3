# LR635: preserve prune cohorts and vary only the supported bundle cutoff

Same historical source-archive families as LR633. The default
1 MiB eligibility cutoff makes every body pack a singleton except
one nginx-sized candidate with no eligible cohort neighbor.
This trial sets the existing BundleBelow option to 2 MiB only;
ownership cohort grouping and all other options remain stock.

| Family | Remote objects (bundles) | Recall GETs, stock → grouped | Extra bytes |
| --- | ---: | ---: | ---: |
| curl | 34 (13) for 57 packs | 57 → 44 | 18,116 |
| nginx | 14 (4) for 19 packs | 19 → 15 | 3,104 |
| zstd | 12 (5) for 20 packs | 20 → 15 | 6,464 |

Actual signed ranges matched the request model at both loopback
delay settings. All reconstructed packs and acknowledged data
matched stock exactly. Request count falls 21–25%, with under
0.02% extra body traffic. Wall times were mixed, and this is not a
recommendation to raise the default, promise a latency gain, or
change a real deployment. The larger cutoff is an operator choice
when its existing grouping and retention behavior suit the store.

Reproduce on the pinned DF79 package plus LR629/lr629_test.go and
this test. Export LR631_CORPUS containing the twelve original
tarballs pinned by LR631, then run TestLR635ConfiguredCohortRecall
once. The endpoint is a separate signed loopback fixture.
