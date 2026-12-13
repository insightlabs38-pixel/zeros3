# LR780: range planning must fit the speculative page budget

Read [WaRP, October 2026](https://arxiv.org/abs/2610.29689), §§2–4 and
6–7, alongside [AnyBlob, PVLDB 2023](https://www.vldb.org/pvldb/vol16/p2769-durner.pdf),
§§2.3–2.8, and [ThinkAhead, FAST 2026](https://www.usenix.org/system/files/fast26-chen.pdf).
WaRP plans the whole query against parallelism and a GET ceiling; its
reported workload does not share ZeroS3's reserved page cache or deliver
early pages independently. AnyBlob distinguishes first-byte latency from
multi-request throughput. ThinkAhead motivates measuring when a page is
needed, not merely whether it arrived over the wire.

The existing ZeroS3 gap rule estimates a transfer-time tradeoff from the
bandwidth-delay product. It then reserves the whole merged span (including
gaps) or drops it and later ranges. That is a second, distinct constraint:
when the page budget cannot fit the merged set, a smaller gap is useful
even if modeled latency favors a larger one. Normalized union alignment
also avoids double-counting pages shared by nearby logical extents.

Run with `node range-budget.mjs`. The six deterministic shapes are
synthetic, not deployment traces. The 216 cases cross three links, three
concurrency limits and four spare-page budgets. Starting with the exact
required page union, fixed gap plus budget-prefix admission failed to
prefetch all needed pages in 57 cases; disabling gap fetch when it would
exhaust the budget achieved full *planned* coverage in these feasible
cases. This is not lost data: underfilled plans fall back to normal reads.

An exhaustive small-window oracle under the same byte budget and
WaRP-style serial/parallel surrogate beat the simple policy in 79 cases
(max cost ratio 1.41), including 28 with a difference of 10% or less.
A strict four-GET cap made full coverage impossible in 81 cases. That is
a reason not to copy a query count cap directly. To qualify a planner,
first measure signed read bytes and demand wait under cold, warm, and
concurrent cache pressure. The surrogate is not actual latency and doesn't
model page-by-page response readiness or inter-request contention.
