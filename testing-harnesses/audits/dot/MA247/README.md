# MA247 complete: avoid building verbose-only inspect indexes

**Selected ordinary DF46 overlay.** The ordinary summary needs only the aggregate reachable-elsewhere and solely-reachable bytes, not the per-digest root-count lookup. Build that map only for explicit chunk listings. Same two authenticated requests, same totals, same unavailable-query semantics, same verbose output. Server membership is untouched: historical MA22 already tested filtering it by requested digests, a separate mechanism.

280 pure aggregation observations and 70 loopback signed reads measured skip-map, capped verbose map, capped length accounting, and duplicate stock. On 16,384 unique digests, summary allocations were 2.62→.87 MB and 209→65 allocations. A 12 MiB native object gave 187 actual chunks; loopback heap medians 594→580 KB in summary, too noisy for a latency claim. The repeat-heavy length-cap arm helped that shape but hurt high-uniqueness and unavailable-query controls, so it stays in the lab.

The exact patch preserved signed store outputs including shared data, history, chunk offsets and empty data. 39 native tests, six focused race tests, standalone build and vet passed. Initial harness import slip preserved in raw evidence.
