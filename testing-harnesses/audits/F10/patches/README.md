# F10 patch manifest

Candidate patches are review artifacts. None is applied to any branch, and none implies a fix.

| Patch | Finding | Base | Kind |
|---|---|---|---|
| `F10-001_plan_cache_reclaims_unused.patch` | F10-001 | `a477f50` | candidate fix + regression test (proof of concept) |
| `F10-002_plan_cache_yields_at_floor.patch` | F10-002 | `a477f50` + F10-001 | partial mitigation + regression test (proof of concept) |

## F10-001_plan_cache_reclaims_unused.patch

- **Base SHA:** `a477f50ae4690b6bc0aea6e84c337c9c3a4d3e7f` (DF26 tested engine). `zeros3.go` at base: sha256 `868965b4…7774`; after patch `166fb8b4…5205`. The same `room`/`finish` code is unchanged at provisional research/next `540ea4b`.
- **Scope:** `zeros3.go` only in `rgPlanCache`: one field (`skipped`), one line in `room()`, the eviction target in `finish()` and its comment (+8/−2). New file `zeros3_f10_plancache_test.go` (`TestF10PlanCacheReclaimsUnusedEntries`).
- **Explanation:** `room()` refuses a new entry when `total+n > budget`. `finish()` evicts entries the pass did not use only while `total > budget`. Entries no pass will use again (another executable's key space after an upgrade, pruned contents, superseded base lists) are therefore never evicted while they fit, and their bytes stop every new entry from being written. The patch counts the bytes `room()` refused during the pass and evicts unused entries, least recently used first, down to `budget − refused`. Entries the pass used are still never evicted, so DF24's rule that an over-budget working set is partly reused instead of rewritten every pass is kept.
- **Reproduction before:** `raw/f10-001_unpatched.log`. After a simulated upgrade with a 3 MiB budget (one generation is 2.52 MB), upgrade passes 2 and 3 are identical: 746 misses, `Written 0`, `Skipped 507`, `Evicted 0`, cache 3.15 MB, the old generation still on disk. The test fails at both of its checks.
- **Reproduction after:** `raw/f10-001_patched.log`. Upgrade pass 1 evicts 216 unused entries; pass 2 writes the 507 refused entries; pass 3 has 0 misses and writes nothing, cache 3.13 MB within budget. At a 1 MiB budget (below the working set) pass 1 evicts the 1146 stale entries, pass 2 fills to 1.05 MB, pass 3 writes 0 and evicts 0 with 52 feature and 80 layout hits.
- **Verification command:** from a clean detached worktree at the base, `git apply --check <patch> && git apply <patch>`, then `go test -count=1 -run '^(TestF10PlanCacheReclaimsUnusedEntries|TestDF24.*|TestAuthorityPlanCacheNeverHidesPhysicalCorruption)$' .` with Go 1.27.0. Before the patch, run only the new test file on the base to see it fail (copy `zeros3_f10_plancache_test.go` alone).
- **Expected result:** unpatched: the new test FAILS (never warm after upgrade; over-budget set not reused). Patched: the new test and the DF24 plan-cache tests PASS.
- **Observed result:** clean worktree `a477f50` + F10-001 + F10-002 via `git apply`: the 13 focused tests PASS (`raw/verify_focused.log`) and PASS again under `-race` with no data race reported (`raw/verify_race.log`). Unpatched: the new test FAILS (`raw/f10-001_unpatched.log`).
- **Limitations:**
  - Proof of concept, not a production-ready candidate. Only the plan-cache tests named above and a focused `-race` run are in scope. The full suite was NOT RUN.
  - When the refused bytes exceed the budget, one pass empties every unused entry (here all 1146), and the next pass rewrites the working set. Convergence is two passes after an upgrade, not one. Confirmed at the default budget with 1,024 families: warm again at the 3rd pass after each of 5 upgrades (`raw/upgrades/patched.jsonl`).
  - It does not address a cache that never shrinks after retention when nothing is refused (F10-002): unused entries are still kept while total ≤ budget.
  - Measured on one 4 vCPU ext4 VM; no other filesystem or host.

## F10-002_plan_cache_yields_at_floor.patch

- **Base:** `a477f50` with `F10-001_plan_cache_reclaims_unused.patch` applied first (both touch `finish()`; F10-002 alone does not apply). `zeros3.go` after both: sha256 `02a883ae…2e01`.
- **Scope:** `rgPlanCache.finish()` (+7/−1). New file `zeros3_f10_spacefloor_linux_test.go` (`TestF10PlanCacheYieldsAtFloor`), which needs a small dedicated filesystem (`ZEROS3_F10_SPACE_DIR`, e.g. a 128 MiB tmpfs) and skips without one.
- **Explanation:** `cacheSpare()` stops the plan cache from growing at twice the automatic free-space floor, but nothing gives back what it already holds; the space gate then refuses payloads (507) while stale disposable entries occupy the filesystem. At the end of a pass the patch evicts unused entries, least recently used first, while `cacheSpare(root, 0)` is false. Used entries are kept.
- **Reproduction before:** `raw/space/yield_unpatched.jsonl`, `raw/space/floortest_f10s.log` (and the same with F10-001 alone: `yield_f10-001.jsonl`, `floortest_f10ps.log`). 128 MiB tmpfs, floor 4.19 MB; plan cache 13.94 MB allocated in 1923 files, two thirds from earlier executables. A 2 MiB signed PUT gets 507. An unchanged pass and an upgrade pass (641 entries refused) give back nothing, and the PUT stays refused. Deleting only `plan-cache/` frees 11.8 MB and the PUT is admitted.
- **Reproduction after:** `raw/space/yield_f10-002.jsonl`, `raw/space/floortest_f10p2.log`. The unchanged pass at the floor evicts 281 unused entries (13.94 → 10.80 MB) until 8.39 MB (twice the floor) is free, and the PUT is admitted; the next pass still hits all 120 earlier contents.
- **Verification command:** in a clean worktree at `a477f50`: `git apply F10-001…patch && git apply F10-002…patch`; mount a small tmpfs; `ZEROS3_F10_SPACE_DIR=<dir on it> go test -count=1 -run '^(TestF10PlanCacheYieldsAtFloor|TestF10PlanCacheReclaimsUnusedEntries|TestDF24.*|TestAuthorityPlanCacheNeverHidesPhysicalCorruption)$' .`
- **Expected result:** unpatched and F10-001-only builds FAIL `TestF10PlanCacheYieldsAtFloor` (PUT still 507 after the pass); with F10-002 it PASSES and the DF24 plan-cache tests still pass.
- **Observed result:** as expected (logs above); clean-worktree run with both patches: 13 PASS, and 13 PASS under `-race` (`raw/verify_focused.log`, `raw/verify_race.log`).
- **Limitations:**
  - Mitigation only: space comes back at the end of the next optimizer pass. Until a pass runs, payloads stay refused. A full fix makes the space gate (or online maintenance) trim disposable caches before it refuses a payload; that is a design change for the owner, not patched here.
  - It gives back only down to twice the floor, so stale entries above that remain (F10-001 and retention still decide those).
  - One `statfs` per evicted entry while short; no measurement on a large cache.
  - The regression test needs a mount the CI may not have; it skips without one.
