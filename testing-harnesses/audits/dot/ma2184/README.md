# MA2184: Bounded history on complete cold-start plans

Run whole native dry plans from cloned, empty plan caches with the qualified MA2179 fresh-price reuse already in both arms. Three 1.875 MiB bodies with repeated source fragments and three distinct compressed-archive bodies are published and reclaimed first; their exact reads are checked. Toggle only the 16-entry fixed history from MA2183. All 28 complete plans preserve exact state/cost/changes.

| Cold fixture | Feature compressions | Allocated bytes | Paired CPU | Paired wall |
| --- | ---: | ---: | ---: | ---: |
| Repeating release fragments | 37 → 11 | 0.999× | 0.650× | 0.637× |
| Distinct compressed bytes | 90 → 90 | 1.000× | 1.002× | 0.993× |

Medians of seven pairs. The repeated-body CPU and wall win in all seven; unique timings are mixed. Neither fixture changes the chosen plan. This is specifically a cold feature/physical pricing workload, not a claim about warm planning, all source shapes or on-disk allocation. To reproduce, apply MA2179, MA2182 and MA2183 generators in that order to pristine DF81, then run the included test.
