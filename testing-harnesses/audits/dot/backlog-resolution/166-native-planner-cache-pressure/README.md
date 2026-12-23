# 166: Actual native planner cache pressure across scoped restart passes

F20-I009/I006/I010 input evidence. Exact DF139 pinned owner 8c8941471b643db3f833a6246fb3f0795041c396 / engine 93e4d6b121baf1c85a95bea369802a5ec3e09c7c. Actual Store with three historical whole-source revisions, three 8MiB ELF windows and three overlapping real 8MiB CLDR/CRD windows, three independent scoped key families. Current native archive-profile plan-only optimizer. Close/reopen the Store before every scoped pass, preserving normal disposable on-disk entries and clearing per-Store caches (not a different process binary). Nine rotating family accesses with native 1MiB and 8MiB cache budgets; off reference first three scopes establishes uncached exact plans.

| Actual repeated scope passes (six) | 1MiB | 8MiB |
|---|---:|---:|
| Optimizer CPU total | 16.05s | 7.14s |
| Option hits/misses | 12 / 28 | 40 / 0 |
| Feature hits/misses | 5 / 13 | 18 / 0 |
| Raw chunk-price hits/misses | 18 / 0 | 18 / 0 |
| Evicted / skipped entries | 26 / 15 | 0 / 0 |
| Written entries / actual cache bytes written | 26 / 1,796,250 | 0 / 0 |
| Peak cache allocation incl earlier cold scopes | 962560 | 2838528 |

Fresh three-scope uncached CPU 15.99s (only three passes, not comparable to nine-pass totals); one- and eight-MiB cold three scopes CPU12.78/13.72s. Repeated low-budget CPU 2.25× larger despite same price hits. All 21 plans match the respective uncached reference exactly; all nine actual contents and deep store verification pass in each arm. One run each, actual host noise. Existing segment cache and DF128 exact H prices work even in constrained case; most opportunity is larger P option entries and features.

No default change. F20-I009 density-aware per-entry regeneration policy has a concrete pressure workload now. Current rank policy protects used same-pass entries, and small shared segments are not independently reclaimable physical files; do not price fictitious individual physical savings. Next evaluate a test-only actual same-rank P admission based on measured native encoder trial time per physical cache byte and compare actual scope CPU/entry churn/plan exactness under pressure, rather than treating the historic GDS replay as a production result. No cache-identity or validation changes.

Reproduce Go1.27, GOMAXPROCS=2, ZEROS3_LZRC131_ROOT and TestBacklogCache166. Raw complete actual producer reuse counters and fixture digests provided.
