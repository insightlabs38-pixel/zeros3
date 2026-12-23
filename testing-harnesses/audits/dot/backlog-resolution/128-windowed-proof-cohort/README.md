# DF138-I2: bounded shared base read within one immutable proof cohort
Independent unmodified owner DF139 8c8941471b643db3f833a6246fb3f0795041c396, engine blob 93e4d6b121baf1c85a95bea369802a5ec3e09c7c. Follow unit125's actual native windowed joint blocks. Two distinct genuine 4MiB text windows from pinned CLDR/CRD source with 12 controlled persistent edits per window. Create actual static/numeric native physical packs, each 64 verified 64KiB source records. Run existing ZH1 path and native authExecState over source pack reads, hashing each full 4MiB member separately to its exact expected SHA-256.

Compare isolated member-order proof with a fresh native reader/verified record memo for each member against frame-order traversal across all members in one explicitly immutable, locally controlled snapshot. One bounded source memo (64KiB/256KiB/1MiB) for both arms, native readPackedH verifies each actually fetched record. Same 32KiB native frames and same output bytes, no skipped member digest. The latter arm shares physical source materialization, not member proof results.

| 256KiB memo | Separate member order | Shared frame order |
|---|---:|---:|
| first source record reads | 784 | 66 |
| first encoded source bytes | 3,260,700 | 274,135 |
| first full 12-member CPU | 125.4 ms | 37.8 ms |
| first total Go allocation | 52.85 MB | 4.90 MB |
| second source record reads | 776 | 65 |
| second encoded source bytes | 3,197,612 | 267,996 |
| second full 12-member CPU | 152.2 ms | 37.0 ms |
| second total Go allocation | 52.34 MB | 4.81 MB |

All 24 independent member hashes agree across every arm. Shared source records and encoded bytes drop about 91.6%, allocation also about 91%. 64KiB memo retains most of the advantage; 1MiB does not improve read count vs 256KiB. Timing single-process indicative, not a native full-store proof speedup. Two controlled immutable pack copies with no concurrent mutation or failure; neither current production proof context nor publication lifecycle changed.

Resolution: strong local proof-cohort economic evidence, suitable only for an explicitly single verified immutable source acquisition and independently checked member digests within a single publication transaction. It is **not** permission to reuse prior validations across separate proofs, replace fresh authoritative verification, or alter current failure/recovery behavior. Native source ownership, concurrent lifecycle, bounded operation scheduling and crash qualification remain necessary. Keep exact code, no native patch or cumulative work.
