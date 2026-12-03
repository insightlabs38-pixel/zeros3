# F10 — Performance economics and resource scalability · STATE

- State: **active** (claimed 2026-12-03T05:57:49Z)
- Run token: `6238cbff779405ec851e3b09036f6d93`
- Lease until: 2026-12-03T07:01:13Z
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
- Lifecycle lanes (code/run_lanes.sh, typescript-js + mime-json): retain lane done (raw pending); retain-off, churn, churn-off, churn-b8 running unpatched.

## Next
- Finish unpatched lanes; run churn and churn-b8 with the patched binary; summarize and reconcile against DF24.
- Profile the unchanged pass (TestF10Scale) to attribute the residual cost.
- Clean-worktree patch verification (DF24 plan-cache tests + new test, focused -race); full suite NOT RUN.
- DF17 pricing: planned_write_bytes vs measured writes from the lanes; remote cache ledger from source + F8 cross-reference.

## Decisions (owner away; recorded here)
- ftp.gnu.org (grep-tar, sed-tar fixtures) is refused by this session's egress proxy (403). No mirror is used. F10 lanes use the npm-hosted DF20 families (typescript-js + mime-json dev, caniuse-json holdout); DF24's full-set receipts are reconciled from its raw rows.
- Owner runs the campaign as separate tasks; this run does F10 only, alongside an F9 task on shared compute. Heavy timing runs are separated and co-location is disclosed.
- Binaries (local, not committed): f10.test sha256 a0627501…dad3 = a477f50 + code/ overlays + new test; f10p.test 7efe64c3…6978 = same + patch. Overlay sha256: lifecycle b9407223…3e70, scale 03a21efd…3b70, regression test eac64ec2…05255.
- The lanes and the F10-001 test ran together for about one minute; the lanes record per-process CPU and I/O (/proc/self/io), which co-running does not change, but wall times in that window are not used.
