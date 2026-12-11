# MA1505: allocate the prefetch page view only when something is owned

Building the full positional page list is necessary for demand copies, but a prefetch fill only consumes slots it owns. Keep the same lock, LRU, readiness checks and hit/wait counters; build a sparse positional view only when the first missing page is added. With no owned pages, refund immediately and launch no worker.

Native ready/pending controls preserved payloads, LRU order, wait hits and final reservations. In a signed in-process S3 origin control over a partly warm object, all three variants fetched 26 pages in five GETs (106,496 bytes), returned each exact range, and incurred no additional GET on replay. The first cold control had a fixture key in the wrong namespace; the corrected control uses the same explicit configured key root for writes and reads. No production behavior was changed for that correction.

| Fully warm ranges | Stock | Refund only | Lazy view + refund |
|---:|---:|---:|---:|
| 1 | 418 ns, 120 B | 68 ns, 8 B | 50 ns, zero B |
| 8 | 2,619 ns, 960 B | 461 ns, 64 B | 349 ns, zero B |
| 32 | 13.76 µs, 3,840 B | 2.05 µs, 256 B | 1.54 µs, zero B |

Reported elapsed time includes enqueue plus drain; no assertion about end-to-end latency. The test prototype isolates the warm benefit from timing of any remote I/O. Before selecting the final patch, compare the hot mandatory-read path against the actual stock binary and qualify normal/race request behavior. The asynchronous budget and admission order remain as before, except immediate refund for work that was never issued.

Reproduce using the engine test diff and fixture at DF71/72.
