# MA2173: Do survivor byte-accounting shadows need full evaluator backing?

The current optimizer constructs survivor shadows for byte totals. An experiment independently skips the unused read/depth caches in that shadow and omits reverse dependency lists there while preserving actual requirements, selected edges, and component accounting. The full active evaluator still uses its original structures. This adds no persisted representation.

160 actual plan runs on public curl and zstd fixtures test current/recompressed pricing, cache/no-cache, and both a report-only and objective-weighted survivor case. Complete plan decisions, summary costs, layouts and survivor counts stay exact. Allocation remains practically flat (most ratios 0.999–1.000; at best 0.993 in the combined small-corpus lane). Timings vary; occasional cold wins do not persist in warmed plans. Keep the explanation and code, not a default independent branch or a broad speed claim.
