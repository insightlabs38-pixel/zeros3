# LR870 · Key arena size gains did not transfer to native lookup time

All four corpora matched exact hit/miss and insertion rank: 193,543
probes per index, including opaque strings. The core Go comparison
did not concatenate anchor/suffix bytes. The six interleaved rounds
used identical shuffled probes per arm.

| Corpus | Flat arena / stock | Anchor-relative / stock | Same stock / stock |
|---|---:|---:|---:|
| curl | 1.292× | 1.831× | 0.987× |
| libarchive | 1.419× | 1.780× | 1.012× |
| CMake | 1.286× | 1.661× | 1.053× |
| Opaque | 1.220× | 1.548× | 0.961× |

These are matched lookup-only medians, not signed restore latency.
Even a flat arena paid 22–42% in this prototype despite lower modeled
key charge; the anchor was worse. Keep per-key strings, and keep this
separate from the independently qualified compact **manifest ID** patch.
