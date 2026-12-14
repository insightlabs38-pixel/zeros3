# MA3193 · Verify density admission with real dependent optimizer misses

LR872's fixed traces showed 9–30 additional reads hit at small
budgets, but they cannot include dependent regeneration that a hit
suppressed in the original trace. Test production cache behavior at
32, 64, 128 and 256 KiB using the same authentic release scopes and
real optimizer graph generation. Compare stock, density with the
original rank guard, and density that also allows smaller equal-rank
entries. Keep used/current-pass and write/free-space protections.
Seed each arm with identical store state, no cross-arm plan cache,
and exact graph digests by scope. Record misses, allocations,
evictions, physical bytes and actual writes separately from timing.
No default change unless improvements persist outside tight budgets.
