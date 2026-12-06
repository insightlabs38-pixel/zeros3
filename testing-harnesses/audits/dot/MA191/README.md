# MA191: Preserve the prefix proof across segment seal retries
**Selected correctness and allocation patch.** Sealing used to append the
index to the segment's reusable rolling hash. If a temporary local write
or sync failed and the segment retried in the same process, the retry
could use a digest that included the index twice. Individual records
remained readable, so an ordinary read did not expose it. Independent
full-pack verification rejected all three baseline retry cases.

Seal now hashes the index on a clone of the durable-prefix SHA-256
state. The standard serialized-state fallback is tested independently.
The candidate publishes exact, fully verifiable packs on retries after
an initial write failure, a short write, and a sync failure. The fsync,
raw row, index/footer, body validation and link/publication order are
unchanged. This is a local fault test, not a power-loss claim.

### Native allocation
The same patch builds the index and footer in one buffer instead of
extending an exact-capacity index into a second buffer. Controlled P2
local temporary-store seal calls, six repetitions per label, two labels per build:

| Rows | Allocated bytes, base → patch | Seal time, medians ms (two labels) |
|---|---:|---:|
| 128 | 591,312 → 581,904 | 0.21/0.39 → 0.32/0.20 |
| 4,096 | 2,749,820 → 2,487,952 | 3.47/3.15 → 3.10/3.93 |
| 32,768 | 13,045,008 → 10,914,876 | 20.43/20.20 → 18.99/16.97 |

Every row-count panel emitted one exact pack ID and one tail length
across the two builds. Each sample independently verifies the complete
pack and reads back native rows. The 32K lane avoids 2.13 MB allocated
per seal; the small timing controls are noisy.

[Reproduce](REPRODUCE.md). A later publication failure after locator
replacement is a separate recovery state, not addressed by this patch.

The original temporary filesystem type was not independently recorded.
