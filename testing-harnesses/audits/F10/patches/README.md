# F10 patch manifest

Candidate patches are review artifacts. None is applied to any branch, and none implies a fix.

| Patch | Finding | Base | Kind |
|---|---|---|---|
| `F10-001_plan_cache_reclaims_unused.patch` | F10-001 | `a477f50` | candidate fix + regression test (proof of concept) |

## F10-001_plan_cache_reclaims_unused.patch

- **Base SHA:** `a477f50ae4690b6bc0aea6e84c337c9c3a4d3e7f` (DF26 tested engine). `zeros3.go` at base: sha256 `868965b4…7774`; after patch `166fb8b4…5205`. The same `room`/`finish` code is unchanged at provisional research/next `540ea4b`.
- **Scope:** `zeros3.go` only in `rgPlanCache`: one field (`skipped`), one line in `room()`, the eviction target in `finish()` and its comment (+8/−2). New file `zeros3_f10_plancache_test.go` (`TestF10PlanCacheReclaimsUnusedEntries`).
- **Explanation:** `room()` refuses a new entry when `total+n > budget`. `finish()` evicts entries the pass did not use only while `total > budget`. Entries no pass will use again (another executable's key space after an upgrade, pruned contents, superseded base lists) are therefore never evicted while they fit, and their bytes stop every new entry from being written. The patch counts the bytes `room()` refused during the pass and evicts unused entries, least recently used first, down to `budget − refused`. Entries the pass used are still never evicted, so DF24's rule that an over-budget working set is partly reused instead of rewritten every pass is kept.
- **Reproduction before:** `raw/f10-001_unpatched.log`. After a simulated upgrade with a 3 MiB budget (one generation is 2.52 MB), upgrade passes 2 and 3 are identical: 746 misses, `Written 0`, `Skipped 507`, `Evicted 0`, cache 3.15 MB, the old generation still on disk. The test fails at both of its checks.
- **Reproduction after:** `raw/f10-001_patched.log`. Upgrade pass 1 evicts 216 unused entries; pass 2 writes the 507 refused entries; pass 3 has 0 misses and writes nothing, cache 3.13 MB within budget. At a 1 MiB budget (below the working set) pass 1 evicts the 1146 stale entries, pass 2 fills to 1.05 MB, pass 3 writes 0 and evicts 0 with 52 feature and 80 layout hits.
- **Verification command:** from a clean detached worktree at the base, `git apply --check <patch> && git apply <patch>`, then `go test -count=1 -run '^(TestF10PlanCacheReclaimsUnusedEntries|TestDF24.*|TestAuthorityPlanCacheNeverHidesPhysicalCorruption)$' .` with Go 1.27.0. Before the patch, run only the new test file on the base to see it fail (copy `zeros3_f10_plancache_test.go` alone).
- **Expected result:** unpatched: the new test FAILS (never warm after upgrade; over-budget set not reused). Patched: the new test and the DF24 plan-cache tests PASS.
- **Observed result:** see `STATE.md` (Verification) for the receipts of the clean-worktree run.
- **Limitations:**
  - Proof of concept, not a production-ready candidate. Only the plan-cache tests named above and a focused `-race` run are in scope. The full suite was NOT RUN.
  - When the refused bytes exceed the budget, one pass empties every unused entry (here all 1146), and the next pass rewrites the working set. Convergence is two passes after an upgrade, not one.
  - It does not address a cache that never shrinks after retention when nothing is refused (F10-002): unused entries are still kept while total ≤ budget.
  - Measured on one 4 vCPU ext4 VM; no other filesystem or host.
