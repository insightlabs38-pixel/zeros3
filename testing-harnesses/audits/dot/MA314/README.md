# MA314: Adaptive LZRC probability trees are not the same as direct bits

**Not selected.** Hold range/refill state local across a probability tree
and reverse tree, preserving every probability update. Exact adaptive
handling lets us measure whether a removed per-bit call translates into
end-to-end decode time rather than assuming the compiler effect matters.

| Native block | Both trees / stock | Forward tree only | A/A |
|---|---:|---:|---:|
| Random | .990 | .987 | 1.007 |
| Code excerpt 1 | .986 | .996 | 1.003 |
| Periodic | .996 | .997 | .995 |
| Distant blocks | .995 | .995 | .987 |
| Primed dictionary | .908 | .961 | .983 |
| Code excerpt 2 | .983 | .985 | 1.028 |
| Code excerpt 3 | .970 | .985 | 1.014 |
| Code excerpt 4 | .999 | .968 | .982 |

Seven matched rotations. The dictionary-specific result is encouraging
but does not support landing a general duplicate of both adaptive loops.
The direct-distance finding is separately tested by MA313.

28,000 arithmetic states preserve adaptive tables, cursor and outputs.
The exact native blocks and truncated comparisons don't change output,
model, or errors. Retain the hunk, but only revisit with authentic
dictionary-heavy cold packs and full record reads.
