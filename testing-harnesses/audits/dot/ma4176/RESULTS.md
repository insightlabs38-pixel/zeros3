# MA4176: native Parquet trailer isolation beats blindly cutting the footer

Real 384/768-column DuckDB files; four native layout conditions each.
The native cold measurement counts verified application source bytes
(including the recipe), not device I/O or network latency. All eight
signed range shapes and signed whole output independently reconstructed
the original bytes with actual representation serving.

| Footer fixture | Stock 8B tail | Inline exact 8B tail | 16KiB naive cut | Store allocated B, all modes |
|---|---:|---:|---:|---:|
| 384 leaf | 162,532 | 101,296 (−37.7%) | 162,487 | 4,345,856 |
| 768 leaf | 156,415 | 95,050 (−39.2%) | 156,372 | 1,216,512 |

A full footer body or a 64KiB optimistic suffix is effectively unchanged
with exact trailer isolation, as is the typed page (+10 B recipe cost).
The 64KiB fixed layout is an identity here: both real footer bodies are
just under that size. The 16KiB layout did not reduce cold tail work
because each of its frames fit the encoder's **16KiB inline threshold**.
It moved all footer bytes into the authenticated recipe, making unrelated
typed-page source work 111.6→172.8KB and 95.9→157.2KB.

[MA4188](../ma4188/PLAN.md) forces genuinely external 16KiB components
as a different experiment. [MA4190](../ma4190/PLAN.md) isolates the small
trailer patch with a guard preventing a boundary-near footer body from
moving inline; the intention is to qualify only that minimal change.

All 64 source rows, eight allocated footprint rows and both exact witnesses
matched ordinary/race.
