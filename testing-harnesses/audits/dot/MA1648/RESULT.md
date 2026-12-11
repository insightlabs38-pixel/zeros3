# MA1648: issue real bounded reads for authenticated unit discovery

DF77/78 `6f3505b4ce112793e6ea6245bd2485b0f8933416`.
Test-only reader coalesces ranges of already scanned records into
a 32 KiB window. If a speculative read cannot complete, return to
the incumbent reads and errors. Retained unit bytes still have
independent ownership, and the same HMAC and sequence checks run.

| Segment mix | Original -> actual file read calls | Original -> bytes returned | Median CPU |
|---|---:|---:|---:|
| Deduplicated, 2,048 units | 6,144 -> 23 | 462,848 -> 685,732 | 7.94 -> 6.50 ms |
| Mixed, 256 units | 947 -> 180 | 58,832 -> 87,332 | 2.90 -> 2.55 ms |
| Wide, 80 units | 328 -> 89 | 18,534 -> 29,426 | 2.46 -> 2.40 ms |

Seven rotated rounds per arm, table uses the smaller record cap
(512 B). All 63 authenticated unit arrays matched. Three exact
signed post-reopen reads passed. The larger 1,024 B cap did not
materially change most call counts. Allocations did not improve.

These are file returns and warm process CPU, not device traffic.
[LR541](../LR541/RESULT.md) gave an optimistic geometry bound;
the verified executable trial confirms the tradeoff, including the
48–59% extra file bytes. Hold a default pending a real cold-pressure
control and a clear policy for mostly unhelpful wide cohorts.
