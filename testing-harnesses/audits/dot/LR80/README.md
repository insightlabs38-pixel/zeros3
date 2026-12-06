# LR80 complete: normal remote reads did not need a gap planner
**LR80_NO_DEFAULT_CHANGE.** Preserve the native variants and sparse replay, but compose no engine patch. All 321 traced stock prefetch windows had exactly one contiguous component after 16 KiB page rounding. The planner had no disjoint physical ranges to price. Requests could still multiply when a different fallback submitted fragments separately, even though the page cache read the same payload.

| Native lane | 64 MiB cache GETs / bytes | 2 MiB cache GETs / bytes |
|---|---:|---:|
| Stock adaptive | 339 / 20,381,696 | 431 / 58,261,504 |
| Fixed raw gap | 344 / 20,381,696 | 431 / 58,261,504 |
| No raw gap | 391 / 20,381,696 | 500 / 59,703,296 |
| Bounded DP with initial fallback | 543 / 20,381,696 | 1,003 / 59,555,840 |
| Physical page union only | 343 / 20,381,696 | 425 / 58,818,560 |
| Bounded DP with physical fallback | 341 / 20,381,696 | 438 / 58,261,504 |

The second 64 MiB comparison used a fresh stock run with 340 GETs and the same bytes. Pure union saved six GETs at 2 MiB but moved 557,056 extra bytes; it is not robust enough to select. The 128 MiB control had the same aggregate bytes. All 15 native runs restored the same ordered 360 logical ranges per run (5,400 byte checks, three authentic objects and three generated). The raw receipts report transport counts, not live S3 or kernel I/O latency.

A different workload does offer leverage: in the synthetic co-demand loopback, the 1/8 excess-page-capped frontier saved 28% of bytes and 32% paired batch latency on delayed clustered requests with eight parallel streams, but issued 5× the calls. Under serial service that same delayed clustered policy ran 3.01× slower. Near strided P=8 used 30% of fixed bytes and 0.66× latency, with 2× GETs. Broad claims based on an arbitrary RTT or a single concurrency are not defensible. The loopback ran 216 batches with 2,160 demanded slice hash checks and explicit real 206 responses; its timings are limited to artificial independent-stream shaping.

The exact small oracle agreed with exhaustive partitions on 4,096 cases. The Go model passed 32,768 seeded coverage/cap pairs with the race detector; its 64-span controlled cost was a few microseconds plus 3,200 allocated B/op. A real integration candidate should start with an existing manifest of several disjoint ranges, measure how often they share a physical object, and compare against a concurrency-aware no-coalescing baseline. This result does not justify inventing a batch API just to use the planner.

[Reproduce](REPRODUCE.md) · [Primary sources](SOURCES.md) · [Additional papers and implementation notes](SOURCES-EXTRA.md)
