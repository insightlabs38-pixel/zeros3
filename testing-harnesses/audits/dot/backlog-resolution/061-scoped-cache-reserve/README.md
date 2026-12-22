# DF41-I8: bound speculative scoped plan-cache eviction

**Accepted independently on DF135** (`6a8f18084021014b79f5b379c56c77554baa746e`, engine blob `09f279f0e8ef237400e423185b922abaf96ff9e2`). Candidate engine `ea83251521954e4a369f32db1631c59768723571`. The exact standalone engine patch is [changes.patch](changes.patch); raw output and both tests are retained. No cumulative patch update or combined qualification accompanies this unit.

DF41 observed that one oversized optimizer slice evicted nearly every unrelated family's cache entries. The current owner still subtracts the *sum* of refused write sizes from the final scoped budget. An impossible admission or many deferred admissions can therefore empty the cache even when those entries cannot all fit on the next pass. Record the largest individually feasible budget-refused admission instead. Physical spare-space eviction remains independent. The complete-store sweep, settled-family supersession, cache rank, cache frame validation, producer keys, and stored formats are unchanged.

## Evidence

| Native cache-file control | Stock | Candidate |
|---|---:|---:|
| 40 entries, one impossible oversized admission: retained | 2 | 40 |
| 40 entries, 100 feasible cache refusals: retained | 2 | 39 |
| Following legitimate admission in the latter case | 1 | 1 |

Actual optimizer fixture: warm 12 evolving families, set 1 MiB budget, add a ten-version 512 KiB family, reclaim, optimize that family, then revisit one unrelated prior family. Across four paired runs, actual write count and skipped count matched (83 writes, six refusals); unrelated eviction fell 18→3, retained allocated bytes rose 675840→983040, unrelated revisit misses 3→0 and writes 4→1. Prior-family elapsed 16.3–18.5ms versus 3.3–5.6ms. The wide pass itself showed variable timing; no aggregate throughput improvement is claimed. The earlier six-family no-pressure fixture had no refusals in either build and is a control, not evidence of pressure benefit.

The policy reserves at most one prospective admission; it may take more separate scoped passes to populate a single new family when multiple feasible entries are refused. It deliberately avoids treating that family as worth the destruction of all unrelated families. The wide slice still has its existing priority/rank mechanism. The next ordinary family is an actual optimizer pass, and the full fixture verifies exact objects.

## Qualification

- [Direct stock](raw/cache61-stock.log) / [candidate](raw/cache61-candidate.log) actual native cache-file control.
- [Pressure stock](raw/cache61-pressure-stock.log) / [candidate](raw/cache61-pressure-candidate.log), followed by paired repeats 2–4 retained under raw.
- [Focused native normal](raw/cache61-focused-0.log) and [outer retire](raw/cache61-focused-1.log): four tests each, all passed.
- [Exact independent replay](raw/replay.log). No combined lane, broad gate, or producer change.

To reproduce, apply the patch to the pinned owner, copy the two files in code into the root test package, and run `go test -run 'TestBacklogCacheScope|TestDF28PlanCacheScopedKeeps|TestDF24PlanCacheEvict|TestDF24PlanCacheExact|TestDF28PlanCacheRetention' -v` on the respective build. The pressure fixture also uses existing DF28 / B5 helpers. The direct test can be run by naming only the engine and that test.
