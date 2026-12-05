# MA60: Exact graph bookkeeping and representation admission

**Verdict: EFFECTIVE.** Closed DF39 a87a40f288f58495b4ec8049522ff31cd2fb4d43, lines 92,273–92,694. Qualified three exact bookkeeping changes and a separate representation-enumeration correctness patch. The search-budget prototype deliberately changes which moves are attempted and is not selected.

## Representation options could disappear

The optimizer asked for every valid representation by setting an extreme negative savings threshold. Around **8.59 GiB of modeled CDC cost** (9,223,372,028 bytes on the measured Go build), multiplying by that threshold and converting to signed bytes produced a negative bound. Migration's price filter then silently removed valid optimizer options.

The test constructs real structural and codec candidates and changes only the estimated aggregate price; it does not allocate a store that large. Stock offered **14 options** under actual prices and **zero** in modeled-large dry and staged runs. [Explicit enumeration](patches/rep-enumeration.patch) preserves all 14, and preserves all 28 on the wider cohort that also exercises progressive abandonment. Direct migration still rejects representations that miss its normal price threshold. Structural verification, format and readback are unchanged. No data corruption or realized storage gain is claimed.

## Exact bookkeeping

| Isolated kernel | Stock → candidate time | Allocated/op |
| --- | ---: | ---: |
| 65,536 isolated partitions | 31.69 → 7.73 ms | 21.04 → 3.15 MB |
| 65,536 connected nodes | 6.59 → 6.26 ms | 1.97 → 1.58 MB |
| 32,768 survivor candidates, keep 1 | 50.15 → 14.13 ms | 1.84 → 1.23 MB |
| Shared-group key, 64 members | 4.6 → 1.1 µs | 792 → 512 B |

Flat member backing retains exact minimum-root order. Prefix identities are interned once per node, not once per edge. The holder key exactly preserves the old decimal bytes and first-improving search order; it drops from 66 allocations to 1. The owner and small-top-K ablations are preserved but not selected. See [paired ranges](raw/partition-pairs.tsv), [survivors](raw/survivor-pairs.tsv) and [key controls](raw/holder-pairs.tsv).

| Native partition phase | Nodes / partitions | Median time | Allocation |
| --- | ---: | ---: | ---: |
| small-8192 | 8192 / 8192 | 2408.5 → 286.7 µs | 2327.8 → 393.2 kB |
| text-wide | 480 / 96 | 100.6 → 74.8 µs | 45.5 → 31.4 kB |
| group-true | 518 / 513 | 93.5 → 19.4 µs | 129.2 → 28.0 kB |

Native partition timings exclude graph construction and solving. Full native scoped, staged, current and joint placement plan receipts were exact; the price-enumeration tests separately exercise real representations.

## Work limits

A native part used nine transitions with a nominal budget of one. A larger shared-group case used **67,616** under a 32,768 budget and captured the full modeled 1 MiB shared saving. [The bounded trial](patches/budget-trial.patch) stayed within **32,768** but found no improving prefix at that cap. Retaining rollback and depth safety is a real tradeoff; do not silently change default optimizer behavior or call this a global hard-cap implementation.

The [selected exact bundle](patches/selected.patch) and independent enumeration fix passed focused native tests, targeted race checks and standalone builds. [Reproduce](REPRODUCE.md) or continue with [MA61](NEXT.md). Neither is merged or validated against the moving development head.
