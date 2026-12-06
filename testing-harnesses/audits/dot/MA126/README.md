# MA126 complete: key exact DEFLATE work to what is needed

**MA126_EFFECTIVE, audit-only.** Select fixed canonical tables plus exact size-only pricing on closed DF44's prepared DEFLATE. The planner's price path now stops once it has the exact winning bit count, without emitting a stream of bytes it would discard. The real encoder still emits the same stream; fixed blocks reuse precomputed RFC 1951 tables including the otherwise unused literal symbols needed for canonical construction. No new format, dictionary, codec selection or reader is introduced.

| Record bytes | Exact price | Plain encode | Context encode |
|---:|---:|---:|---:|
| 24 | 0.805× | 0.806× | 0.815× |
| 64 | 0.779× | 0.780× | 0.653× |
| 192 | 0.754× | 0.817× | 0.649× |
| 768 | 0.621× | 0.905× | 0.895× |
| 4,096 | 0.800× | 0.905× | 0.932× |

Median paired elapsed-time ratios against the exact preferred DF44 overlay, six rotated one-core warm rounds. The price-only lane is separately reported. These are in-process microbenchmarks, not throughput, write amplification, or a claim of less allocated memory. Most warmed price cells were already at zero allocations. The stamp variant passed byte-exactness, but the first round showed mixed results for large records and additional rollover/state complexity; retain it as an independent experiment, not the default audit selection.

**Qualification.** 6,120 exact stock-oracle comparisons per lane include natural and constructed sizes, nil/short/full contexts, and limits immediately below, at and above actual output. 96 cross-inflater checks per lane; 66,000 reused encoder calls test stamp rollover. Price+fixed also passed five native DF44 tests, focused race, 152,800 differential fuzz executions, vet and a CGO-disabled trimpath build. Root was not rerun in full.

Selected zeros3.go SHA-256 a277087c0358fc3839d0298ec1e34f891bd32f59d5bf18cf8a970acb0802f190. Only audit/dot is written. The next angle is a mathematically safe lower bound that avoids exact dynamic-tree construction when fixed or rejected is already provable.
