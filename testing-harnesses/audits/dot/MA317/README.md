# MA317: Deterministic refill groups do not improve the selected direct-bit loop

**Preview only.** A direct bit halves its range without any adaptive
feedback. For a normalized range, the first refill is its width minus 24
bits away; afterward exactly eight bits separate refills. The preview
uses that schedule, keeping the incumbent fallback whenever range is
already below the threshold (including exceptional input states).

100,000 arithmetic states and eight native codec lanes match incumbent
output and final registers. Native block loops do not change refill count,
input consumption, fail-closed truncation, or probability state.

| Block/primitive | Scheduled / selected branch | A/A |
|---|---:|---:|
| 6-bit direct primitive | 1.049 | .973 |
| 20-bit direct primitive | .991 | .917 |
| Native code excerpt 1 | 1.003 | 1.004 |
| Native code excerpt 2 | 1.042 | 1.014 |
| Native primed dictionary | .929 | .963 |
| Native code excerpt 4 | 1.016 | 1.001 |

The removed per-bit refill check does not repay amortized group setup on
this corpus. Narrow improvements do not justify replacing MA313.
