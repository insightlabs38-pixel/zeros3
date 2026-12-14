# MA2991 · A bounded guard selects fully interleaved queries

Four contiguous windows, at most 256 locator hints, simulate
the existing eight-handle cache. Require two clearly churned
windows; bypass remote packs and disk-locator runs. All 96
timed signed responses and the DF93 oracle variants matched.

| Native fixture | Stock → guarded opens | Guarded path |
|---|---:|---|
| Clustered | 128 → 127 | Original order |
| Interleaved | 7,179 → 125 | Physical order |
| 25% interleaved | 2,060 → 2,073 | Original order |

In the fully interleaved lane, the guarded arm used 0.649×
CPU and 0.764× elapsed (both 8/8 better), while A/A was near
parity. Clustered timing is noisy and the guarded arm took
the same old order. The guard misses a real partial case:
forced offset ordering took 0.857× CPU and opened 128 packs
on that lane. MA2992 checks a relaxed threshold with both
sparser and clustered controls before selection.
