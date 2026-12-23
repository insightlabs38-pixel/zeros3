# DF137-I3 related: reusable verified pack repeat-sketch scratch
Independent exact owner DF139 8c8941471b643db3f833a6246fb3f0795041c396, engine SHA blob 93e4d6b121baf1c85a95bea369802a5ec3e09c7c. The new native worker already scans a verified record entirely and keeps only segment hashes, record ordinals and float32 costs. However, each record separately allocates read/decode bytes and a complete list of cuts despite the worker's serial reuse. Candidate reuses native authenticated packHandles scratch and one bounded refCut slice per worker, then consumes both before the next record. No caching previous proofs, no changed samples/costs/rounding or eligibility, no persisted state.

Actual native CDC and published packs from real structured CLDR/CRD, real historical Go source, scientific arrays and actual PyPI release wheels, raw/reference/static/numeric/relative coding. Two stock/candidate interleaved processes; five sketch scans after one warm-up per pack; native pack identities and the entire ordered record digest, segment hash, ordinal and exact Float32bits(cost) digest agree across all arms.

| Actual native pack | Stock total allocated per sketch (MB) | Candidate (MB) | Reduction |
|---|---:|---:|---:|
| Text reference | 27.88 | 6.22 | 77.7% |
| Text raw | 14.34 | 1.08 | 92.5% |
| Numeric | 16.12 | 2.17 | 86.6% |
| Wheel reference | 9.67 | 4.40 | 54.5% |
| Wheel raw | 4.92 | 1.09 | 77.9% |

Figures are mean cumulative allocator counter per sketch, not peak memory/RSS. Text/reference five-scan CPU 480–843ms stock versus 388–400ms candidate; text raw 228–231→199–200ms; wheel raw 84–98→63–70ms. Numeric timings vary, wheel reference modest gain. Allocation is primary, no broad maintenance throughput claim. The previous unit123 raw wheel eligibility screen remains held; this improvement changes the cost of a sketch already selected by the existing policy, not how often it runs. Persistent at-ingest sketch construction is a separate architectural idea.

First harness attempted to call native sketch on a staging filename and correctly rejected it; fixed by using actual verified published pack and native locator, failed receipt retained; unrelated cloud interruption also retained.

Exact owner source-map and compiled producer identity independently regenerated with owner DF139 generator, then tested. Changes.patch contains the entire single independent source change including derived bookkeeping, source-only.patch retains implementation, and derived-owner.patch separates generated identity bookkeeping. No cumulative work.

Qualification: all five original sketch identities match in both independently compiled latest-owner ordinary and outer-retire modes. Both compiled producer identity checks pass; targeted native numeric, wheel reference and wheel raw race runs pass. Outer-retire is a focused configuration control, not full authority suite; no blanket gate or assertion relaxation.
