# MA1967: Region graph phase timing on actual release stores

Six additional rotated fresh-process pairs use the same
immutable stores as [MA1958](../MA1958/), with no plan-cache
lookups. All graph signatures, feature counts and encode counts
still match. Use the engine's already-recorded phase counters.

| Corpus | Stock / candidate extraction ms | Stock / candidate verification ms | Stock / candidate whole CPU ms |
|---|---:|---:|---:|
| curl | 29.17 / 29.93 | 181.38 / 203.23 | 563.64 / 611.66 |
| nginx | 37.32 / 36.38 | 415.14 / 410.07 | 1291.53 / 1273.70 |

No reliable speed claim for whole plans at this scale. Exact
plans and isolated microbenchmarks support keeping the
independent components, not multiplying their phase gains.
A&A same-binary noise calibration is separate.

Recreate the stores using MA1958 and LR620's exact release
archives. Build stock and MA1957 test binaries with this test
and LR620's helper; set MA1967_ROOT/ARCHIVES/FAMILY/ROLE. Use
the same existing seeded stores for both modes.
