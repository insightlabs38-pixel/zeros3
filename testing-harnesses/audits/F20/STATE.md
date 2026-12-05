# F20 state

- Batch: F20 Long-Lived Analytical Reuse and Semantic Cache Economics
- State: **closed: COMPLETE** (claimed 2026-12-05T07:52Z, closed 2026-12-05T10:24Z)
- Run token: 1c8d3b291a10ec1c11d029c5e9de54b4
- Lease-until: released at close
- Audit branch tip at claim: 4e8644d (F19 close: NEGATIVE_WITH_EVIDENCE; terminal close verified on remote)
- Primary source pin: a87a40f (DF39 close, DF39_PARTIAL); engine zeros3.go sha256 4c796ba7, go.mod 9ecf9246
- Development state at claim: research/next 2caeb6b (DF40 active, token cb42186f..., not a stable baseline)
- Main at claim: 2ac9caba60cc050a595cefef7b791aa718803c0e
- Dot: audit/dot a2d15d4 (MA48 active), read only
- Toolchain: go 1.27.0 (auto-downloaded by the go command on first use in this container, per go.mod)
- Host: 4 vCPU, 15 GiB RAM, about 30 GB free disk

## Next step
None for F20. F21 gate: GO, narrow and falsification first (F21_GATE.md); F21 needs its own claim, a capacity check
and step 1 alone before anything else.

## Progress
- 2026-12-05T07:52Z: claim.
- 08:10Z: startup reading done; plan-cache identity mapped (binds executable SHA-256; Go VCS stamp and build path
  make every commit, even doc-only, a cold cache). Static closure identity tool built (code/pcident). Research
  build series made in a disposable worktree on a87a40f (never pushed). Dev corpus and 2569-op trace ready.
- 08:39Z: dev batch A done (9 lanes, all exact: 2,531 versions read, verify -deep clean). Cache on vs off: identical
  plans every epoch, optimize CPU 184 vs 794 s. Upgrade schedule with executable binding 348 s; semantic identity
  269 s. Canary found two design faults in the research patch (F entries carry store-state prices, so byte
  comparison false-fails; trust was not revoked after a failure, so a rollback reused a mutant's entries).
- 09:13Z: batch B done (kind ablations, 8 MiB budget, cache-off on the upgrade schedule, no-prune probe), all
  exact. Delta options (P) carry almost all reuse value (503 of ~610 CPU-s saved); an 8 MiB budget triples
  optimize CPU. v3 builds and the semantic-identity reruns are next.
- 09:19Z: reproducible flags (-trimpath -buildvcs=false) give one identical executable for the other-path
  and doc-only builds; the CLI-string commit still changes it. Semantic identity with patch 3: 260.6 CPU-s vs
  348.2 executable-bound and 188.9 no-upgrade, 152 canary checks, 0 failures, identical plans every epoch.
- 09:23Z: HOLDOUT.md frozen (H1-H9) before any holdout content fetch. Mutant m1 under patch 3: canary fails on
  upgrade (15) and on rollback (18), each followed by a purge; plans still identical to cache-off. A digest guard
  (regenerate and compare the committed constant) flags m1 at build time and passes the doc and CLI commits.
  Registry metadata probe for the F21 gate: keep-last-2 prune removes the natural base of 132 of 3,673 releases.
- 09:32Z: batch C verified exact; holdout fetched (sha512-checked) and its lanes started. Lifetime receipts:
  no entry of the executable-bound lanes is reused after any identity change; semantic identity reuses 1,502.
- 09:38Z: patch 4 prediction frozen (DECISIONS D12) before its lanes run; research patches exported and checked
  with git apply on a87a40f (patches/series-a to c, each identical to the tested commit).
- 09:44Z: holdout done, H1-H9 all PASS as frozen (raw/holdout/holdout-verdicts.tsv). Every lane exact (4,844
  versions read back, verify -deep clean, plans identical to cache-off). Optimize CPU: cache off 427.7, no-upgrade
  81.5, executable-bound upgrades 168.3, semantic identity 132.0, retention 146.6 / 113.1 CPU-s.
- 10:03Z: X1 retrospective done: across the 15 release upgrades DF24 to DF39, 20,726 same-key cached entries were
  compared and none differed; every key changed at DF25 and DF30 (a new internal policy switch appended to the keyed
  list) and DF34 added 136 entries. Executable identity discarded the whole cache at all 15. Poison variants next.
- 10:06Z: poison done (F20-013): all 13 damaged-cache variants read back exact and verify -deep passed. Truncated,
  undecodable and garbage entries are misses; a same-kind payload re-framed under another key passes the CRC and
  is served (F and D reject it by their own identity); swapped P entries changed the plan, and apply refused 25 of
  its 28 changes, so nothing wrong was written. Patch 4 lanes running.
- 10:19Z: patch 4 PASS as frozen (D12, D12a; raw/lanes4/p4-verdict.tsv): value-ranked eviction cut the optimize CPU
  excess over unbounded from 459.6 to 231.1 CPU-s at 8 MiB (0.50x) and from 140.4 to 45.6 at 16 MiB (0.32x), plans
  identical to cache-off at every epoch, every version exact. Delta-option repeat misses 3,634 -> 286 at 8 MiB.
  FINDINGS (F20-001..013), HANDOFF (H01..H08) and LIFETIME.jsonl generated.
- 10:24Z: engine plan-cache tests on the patch-4 tree (raw/tests/plancache-tests.tsv): all pass with the switches off
  and with value eviction at the default budget; semantic identity fails TestDF28PlanCacheUpgrade by design and its
  canary 6 DF24 warm-pass tests. README, METHOD, REPRODUCE, ARTIFACTS, F21_GATE and MANIFEST finished.
- 10:24Z: close: COMPLETE. Every planned hypothesis evaluated (dev, frozen holdout H1-H9 PASS, X1, poison, patch 4
  frozen D12 PASS). No CRITICAL or HIGH finding from F20; F8-002 HIGH carried (F20-H07). F21 gate GO (narrow).
