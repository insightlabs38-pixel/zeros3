# MA2686: test exact early bundle deduplication before sorting

Native Go comparison uses the actual pinned DF89/DF90 planner function.
SHA-256 of 8,192 actual CMake small members supplies the natural stream
(7,577 unique); 100,000-row controls isolate distribution and phase changes.
Sorted outputs and the contradictory-length rejection matched stock in
focused and race tests. These candidates do not change the engine.

| Workload | Stock | Recent table | First sample | Global map |
|---|---:|---:|---:|---:|
| CMake actual | 1.97 ms / 0.29 MB | 2.19 / 1.39 | 2.02 / 0.29 | 3.07 / 2.77 |
| All unique | 30.35 / 3.60 | 32.41 / 20.69 | 31.58 / 3.60 | 51.33 / 33.11 |
| Clustered repeats | 15.96 / 3.60 | 1.62 / 0.20 | 1.71 / 0.20 | 3.37 / 0.08 |
| Spread repeats | 32.22 / 3.60 | 16.89 / 10.25 | 29.65 / 3.60 | 6.69 / 2.75 |
| Repeated then unique | 28.86 / 3.60 | 31.85 / 20.69 | 34.91 / 20.69 | 47.37 / 33.11 |
| Unique then repeated | 8.55 / 3.60 | 1.48 / 0.20 | 7.95 / 3.60 | 3.17 / 0.13 |

Median over five runs; MB is allocated bytes, not retained heap. The
stock control starts with a clone of an already built slice, so the
numbers isolate descriptor processing, not complete ingest/export.
An early positive sample can trigger excess growth and an early negative
misses a late repeat phase. No default change. [LR787](../lr787/README.md)
models per-window decisions without suppressing contradictory lengths.
