# MA248 complete: exact bounded hash buckets for large object diffs

**Selected ordinary DF46 audit overlay.** LR156's compact sort saved memory but was too slow. Count native digest prefix populations, partition position indices into 256 bins, and reuse one exact full-string map per bin. Preserve direction-specific byte sums, duplicates, divergence, content and metadata identity. Use reference maps under 32,768 combined references or when one bucket is concentrated; reject oversize indexes before allocating them. A digest prefix only assigns a group, never determines membership. Neither descriptor is mutated.

| Exact full report | Stock → selected cumulative heap | Paired wall | A/A |
|---|---:|---:|---:|
| Sparse | 2.62→.248 MB | .945× | 1.059× |
| High overlap | 2.62→.248 MB | .889× | .988× |
| Repeated | 2.62→.304 MB | 1.043× | 1.025× |
| Skewed | 1.78→.144 MB | .767× | 1.056× |
| Balanced at 32,768 refs | 1.75→.378 MB | .913× | .850× |
| All one prefix | 1.75→1.75 MB | .968× | .994× |

The load boundary was exercised just below, at and above it, with balanced, skewed and repeated holdouts, deliberate shared-prefix fixtures, all 256 bucket values and irregular strings. Small native Git sources kept their original allocations. The first pre-guard allocation was removed after seeing the concentrated case; the guarded fallback scans just prefix counts. The exact branch had 462 differential full reports, 21 native and 19 race tests, signed diff checks, standalone build and vet. Adopt for memory pressure; not a universal timing improvement.
