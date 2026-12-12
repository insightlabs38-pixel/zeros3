# MA2187: Cold whole-plan holdout with separated repeat patterns

Start from MA2179 in both arms. Replace MA2184's repeated single fragment with a native body that cycles five distinct source fragments from an older zstd release. The separate unique-body control uses different release archive bytes. Inputs are published and physically reclaimed through normal maintenance, then copied to fresh cold-plan-cache stores.

| Fixture | Feature compressions | Allocated bytes | Paired CPU | Paired wall |
| --- | ---: | ---: | ---: | ---: |
| Separated repeats | 34 → 15 | 1.000× | 0.908× | 0.884× |
| Unique compressed bytes | 90 → 90 | 1.000× | 1.030× | 1.031× |

Medians of seven interleaved pairs (alternating which arm runs first). The repeat wall wins five pairs; unique timing is mixed (two wins, five losses) despite no change in compression count. All 28 complete plans are exact, including the repeated fixture's one selected transition. This supports MA2185 on workloads with repeated missing chunks, not a no-regression claim for all unique input. Reproduce using MA2179, MA2182 and MA2183 generators in that order.
