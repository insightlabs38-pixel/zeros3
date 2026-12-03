# F10 — Performance economics and resource scalability · STATE

- State: **closed: LIMITED** (claimed 2026-12-03T05:57:49Z, closed 2026-12-03T07:12Z)
- Run token: `6238cbff779405ec851e3b09036f6d93`
- Lease: released at close
- Audit branch base: `6e2496619e7ff0a93f32c761176511223993fc01` (DF26 close: DF26_EFFECTIVE on research/next)
- Audited source (primary): `a477f50` (DF26 tested engine; no `*.go` change to 6e24966)
- Provisional newer revision: research/next `540ea4b` (DF27 active, not closed; triage only)
- main at claim: `2ac9caba60cc050a595cefef7b791aa718803c0e` (not touched)

## Completed
- Read 00_CAMPAIGN_START.md and F10_PERFORMANCE_ECONOMICS.md in full; verified DF26 terminal close on origin/research/next.

- Read DF20/DF24/DF26 reports, receipts and harness; traced plan-cache code (zeros3.go 88683-89010 at a477f50).
- code/fetch_npm.py: fetched the npm-hosted DF20 fixtures (typescript-js, mime-json, caniuse-json), all wire/object SHA-256 match fixtures.tsv.
- code/zeros3_f10_lifecycle_linux_test.go: lifecycle overlay with per-directory ledger, PlanReuse per pass, cache used/unused split, per-epoch retention, quiet epochs, reopen, simulated executable upgrade.
- Scaling ladder (TestDF24Scale 64/256/1024 families, 193–3073 contents): raw/scale_df24_ladder.jsonl. Fresh analysis per incremental pass stays at 21 encodes / 4.4 MB; the unchanged-pass residual grows from 0.83 to 1.30 ms per content.
- **F10-001 published** (CONFIRMED, MEDIUM): plan cache never reclaims entries no pass uses while total ≤ budget, so new entries are refused forever (upgrade lock-up). Unpatched/patched logs in raw/, candidate patch + regression test in patches/ (manifest patches/README.md). `git apply --check` passes on pristine a477f50.
- Lifecycle lanes done (code/run_lanes.sh, typescript-js + mime-json, 14 epochs + post-retention pass): retain, retain-off, churn, churn-off, churn-b8, churn-b24 unpatched; churn, churn-b8, churn-b24 with F10-001. Rows raw/lanes/*.jsonl.gz, receipts raw/lanes/receipts.jsonl, tables raw/lanes/summary.txt. Retain lane reproduces DF24's shape (optimize CPU 58.1 s vs 264.4 s cache off = 0.22x; write amp 1.131 -> 1.529).
- churn-b8 (DF24's 8 MiB configuration) after the simulated upgrade at epoch 6: 0 hits, 30-45 refused entries every pass, 8.39 MB cache of which <=0.01 MB used; optimize CPU equals cache off. With F10-001 the same lane returns to warm passes (0.0-0.1 s) by epoch 9.
- F10-002 (MEDIUM): on a 128 MiB tmpfs a signed PUT gets 507 at the free-space floor while plan-cache/ holds 13.94 MB, two thirds stale; no optimizer pass gives space back. Mitigation patch patches/F10-002 (stacked on F10-001) passes its regression test; unpatched and F10-001-only builds fail it.
- F10-003..006 (LOW): remote disk cache 1.25x its bound with scattered pages; plan-cache budget counts logical bytes (1.83x allocated with 4 KB entries); DF17 write gap still open (2.5x optimize-phase, 5.3-6.3x with placement); cache keeps 95% dead entries after retention.

## Completed after the first checkpoint
- Upgrades at the default 256 MiB budget, 1,024 generated families (raw/upgrades/): unpatched, from the 4th upgrade every unchanged pass is cold (110-119 CPU-s vs 3.7 warm); with F10-001 every upgrade is warm again by its 3rd pass. Added to F10-001.
- CPU profile of the unchanged pass at 768 and 3,072 contents (raw/profile/): candidate generation is 91% (4.01 of 4.4 CPU-s); F10-007 (LOW).
- Focused -race run on both patches: 13 PASS, no data race reported (raw/verify_race.log).

## Close
- Verdict LIMITED: the scope of F10 A-D was investigated and concluded with these exclusions: GNU-hosted DF20 families (proxy 403, no mirror), real cloud and remote GET cost, cold-read rescaling of DF17's 1.8x, signed-HTTP latency under maintenance, the CLI authority memory path, other filesystems, full root suite NOT RUN.
- Findings F10-001..007: 2 MEDIUM, 5 LOW, no CRITICAL or HIGH. Patches are proofs of concept, not applied anywhere.
- Mapping (FINDINGS.tsv df_destination): F10-001/004/006 DF24 plan-cache follow-up; F10-002 DF27/DF28 resource admission; F10-003 DF23 remote-cache follow-up (DF28+); F10-005 DF28/DF29 cost model; F10-007 DF27 cost model. F12/F14 may reuse LEDGER.md tables.
- Disposable state removed: tmpfs /tmp/f10space unmounted, memory cgroups removed, lane stores deleted by the tests. Local worktrees and binaries are outside the repository and are not needed to reproduce.

## Decisions (owner away; recorded here)
- ftp.gnu.org (grep-tar, sed-tar fixtures) is refused by this session's egress proxy (403). No mirror is used. F10 lanes use the npm-hosted DF20 families (typescript-js + mime-json dev, caniuse-json holdout); DF24's full-set receipts are reconciled from its raw rows.
- Owner runs the campaign as separate tasks; this run does F10 only, alongside an F9 task on shared compute. Heavy timing runs are separated and co-location is disclosed.
- Binaries (local, not committed): f10.test sha256 a0627501…dad3 = a477f50 + code/ overlays + new test; f10p.test 7efe64c3…6978 = same + patch. Overlay sha256: lifecycle b9407223…3e70, scale 03a21efd…3b70, regression test eac64ec2…05255.
- The lanes and the F10-001 test ran together for about one minute; the lanes record per-process CPU and I/O (/proc/self/io), which co-running does not change, but wall times in that window are not used.
- Pressure runs use a tmpfs mounted at /tmp/f10space and memory cgroups created under /sys/fs/cgroup/memory (both local to this container; removed after use).
- Co-location: the unpatched upgrade run overlapped the focused race run (06:36-06:43Z), and the patched upgrade run overlapped the profile run (06:52-06:55Z); an F9 session may share the host throughout. Only per-process CPU, I/O counters and profile proportions are used; cold-pass CPU is not compared between the two upgrade runs (unpatched 106-119 s, patched 120-132 s), only warm against cold within each.

## Verification (clean worktree)
- /home/user/applycheck = pristine a477f50 + F10-001 + F10-002 via `git apply` (zeros3.go sha256 02a883ae…2e01). Go 1.27.0. With ZEROS3_F10_SPACE_DIR on a 128 MiB tmpfs: TestF10PlanCacheReclaimsUnusedEntries, TestF10PlanCacheYieldsAtFloor, TestDF24PlanCache{Exact,ApplyEquivalent,Incremental,Params,Damage,CannotHideRot,Restart,Evict}, TestDF24WorkBudget, TestDF24IncrementalLifecycle, TestAuthorityPlanCacheNeverHidesPhysicalCorruption: 13 PASS; TestDF24Scale SKIP (env-gated). raw/verify_focused.log. The same 13 tests under `go test -race` (Go 1.27.0, 617 s, 06:31-06:43Z): 13 PASS, no data race reported, exit 0 (raw/verify_race.log). Full suite NOT RUN.
