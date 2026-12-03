# F10 — Performance economics and resource scalability · STATE

- State: **active** (claimed 2026-12-03T05:57:49Z)
- Run token: `6238cbff779405ec851e3b09036f6d93`
- Lease until: 2026-12-03T07:42:00Z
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

## Next
- Done: TestF10Scale 1024 families, 5 simulated upgrades at the default 256 MiB budget, unpatched (raw/upgrades/unpatched.jsonl): from the 4th upgrade every unchanged pass is cold (110-119 CPU-s vs 3.7 warm); 14,887 then 17,509 entries refused, 0 evicted.
- Running: the same with F10-001 (3 passes per upgrade), and a CPU profile of the unchanged pass at 256 and 1024 families (run alongside; each single-threaded on 4 vCPU; only CPU and profiles used).
- Then README scaling paragraph, F10-007 (unchanged/incremental pass CPU is store-proportional), close.
- Written, this checkpoint: README.md, METHOD.md, REPRODUCE.md, LEDGER.md (lanes, unit economics, allocation, disk pressure, remote cache, memory).

## Decisions (owner away; recorded here)
- ftp.gnu.org (grep-tar, sed-tar fixtures) is refused by this session's egress proxy (403). No mirror is used. F10 lanes use the npm-hosted DF20 families (typescript-js + mime-json dev, caniuse-json holdout); DF24's full-set receipts are reconciled from its raw rows.
- Owner runs the campaign as separate tasks; this run does F10 only, alongside an F9 task on shared compute. Heavy timing runs are separated and co-location is disclosed.
- Binaries (local, not committed): f10.test sha256 a0627501…dad3 = a477f50 + code/ overlays + new test; f10p.test 7efe64c3…6978 = same + patch. Overlay sha256: lifecycle b9407223…3e70, scale 03a21efd…3b70, regression test eac64ec2…05255.
- The lanes and the F10-001 test ran together for about one minute; the lanes record per-process CPU and I/O (/proc/self/io), which co-running does not change, but wall times in that window are not used.
- Pressure runs use a tmpfs mounted at /tmp/f10space and memory cgroups created under /sys/fs/cgroup/memory (both local to this container; removed after use).

## Verification (clean worktree)
- /home/user/applycheck = pristine a477f50 + F10-001 + F10-002 via `git apply` (zeros3.go sha256 02a883ae…2e01). Go 1.27.0. With ZEROS3_F10_SPACE_DIR on a 128 MiB tmpfs: TestF10PlanCacheReclaimsUnusedEntries, TestF10PlanCacheYieldsAtFloor, TestDF24PlanCache{Exact,ApplyEquivalent,Incremental,Params,Damage,CannotHideRot,Restart,Evict}, TestDF24WorkBudget, TestDF24IncrementalLifecycle, TestAuthorityPlanCacheNeverHidesPhysicalCorruption: 13 PASS; TestDF24Scale SKIP (env-gated). raw/verify_focused.log. The same 13 tests under `go test -race` (Go 1.27.0, 617 s, 06:31-06:43Z): 13 PASS, no data race reported, exit 0 (raw/verify_race.log). Full suite NOT RUN.
