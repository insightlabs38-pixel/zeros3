# MA3165 · End-to-end signed scrub, fixed-delay replay

All 60 whole verification runs matched. Dense grouping reduced origin GETs from 12 to 7, with 5,652 extra wire bytes (13,031,826 to 13,037,478). Scratch was capped at 4 MiB per worker. The signed loopback delay was injected per GET, not measured WAN latency.

| Delay / workers | Grouped vs stock | Same path vs stock | Faster pairs | Pass |
|---|---:|---:|---:|---|
| 0 ms / 1 | 1.042× | 0.968× | 2/5 | No |
| 0 ms / 2 | 1.242× | 0.997× | 0/5 | No |
| 25 ms / 1 | 0.622× | 0.688× | 5/5 | No |
| 25 ms / 2 | 0.718× | 1.008× | 5/5 | Replay only |

The one-worker 25 ms control moved too far to establish a win. The two-worker crossover rules out unconditional grouping. Keep defaults; MA3168 tests a gate based on existing response timings and intentionally shifts the delay mid-pass. See [paired measurements](raw/paired.json) and [recipe](PLAN.md).
