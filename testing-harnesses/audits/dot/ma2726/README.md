# MA2726: Use views into the finalized pack candidate order

Partition already ordered candidates with capped slice views. Folding
a short tail extends the previous contiguous view; appending through
a returned view cannot overwrite an adjacent batch. The three callers
(compact, repack and loose tier rebalance) finalize order before
planning and do not change the source afterward. Repacking also
compacts its per-tier candidate slice in place only after all copy
probes have joined, keeping exactly the survivors' prior order.

450 differential cases matched partition sizes, order and deferred
tails. A physical check staged and verified 24 byte-identical pack
pairs across hot, warm and cold tiers, with and without compression.
Compact, repack and tier-order regressions are exercised separately.
The full physical repack timing is a separate follow-up.

| Isolated batching, candidate count / target | Stock → views allocated | Median time |
|---|---:|---:|
| 32,768 / 4 MiB | 4.184 MB → 15.7 KB | 1.52 ms → 33.7 µs |
| 262,144 / 32 MiB | 40.807 MB → 15.7 KB | 8.18 ms → 187 µs |
| 1,048,576 / 32 MiB | 163.218 MB → 59.3 KB | 36.48 ms → 2.36 ms |

Four warmed in-process repetitions, excluding the common input
inventory. These are planner savings, not a claim about writing,
compression or total maintenance latency. No packing rule or stored
format changes.

Code-only independently from MA2709
`181564091a87c519b101d643ddbbba4376b92c61`. Result
`3343f8e720c14c0a225e35b06446b0b699d5afbc`.

Seven focused and seven race groups passed. The long race group
compares very many boundary and append-isolation cases; it is not
a full suite run. The staged wire copies and release/rebalance
tests were exact. Dedicated carry-filter normal and race tests match
the original survivor order. At 131,072 candidates the isolated filter
went from 32.44 MB of additional allocation to zero (input storage
already exists); median time was 7.87 ms versus 0.72 ms. No full-repack
speedup is inferred.
