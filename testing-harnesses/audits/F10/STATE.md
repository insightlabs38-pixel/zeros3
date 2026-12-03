# F10 — Performance economics and resource scalability · STATE

- State: **active** (claimed 2026-12-03T05:57:49Z)
- Run token: `6238cbff779405ec851e3b09036f6d93`
- Lease until: 2026-12-03T06:47:48Z
- Audit branch base: `6e2496619e7ff0a93f32c761176511223993fc01` (DF26 close: DF26_EFFECTIVE on research/next)
- Audited source (primary): `a477f50` (DF26 tested engine; no `*.go` change to 6e24966)
- Provisional newer revision: research/next `540ea4b` (DF27 active, not closed; triage only)
- main at claim: `2ac9caba60cc050a595cefef7b791aa718803c0e` (not touched)

## Completed
- Read 00_CAMPAIGN_START.md and F10_PERFORMANCE_ECONOMICS.md in full; verified DF26 terminal close on origin/research/next.

- Read DF20/DF24/DF26 reports, receipts and harness; traced plan-cache code (zeros3.go 88683-89010 at a477f50).
- code/fetch_npm.py: fetched the npm-hosted DF20 fixtures (typescript-js, mime-json, caniuse-json), all wire/object SHA-256 match fixtures.tsv.
- code/zeros3_f10_lifecycle_linux_test.go: lifecycle overlay with per-directory ledger, PlanReuse per pass, cache used/unused split, per-epoch retention, quiet epochs, reopen, simulated executable upgrade.
- Scaling ladder (TestDF24Scale 64/256/1024) running.

## Next
- Lifecycle lanes (cache default / off / small budget; retain-all vs keep=2 churn; upgrade; quiet); scaling; DF17 pricing check; remote cache ledger.

## Decisions (owner away; recorded here)
- ftp.gnu.org (grep-tar, sed-tar fixtures) is refused by this session's egress proxy (403). No mirror is used. F10 lanes use the npm-hosted DF20 families (typescript-js + mime-json dev, caniuse-json holdout); DF24's full-set receipts are reconciled from its raw rows.
- Owner runs the campaign as separate tasks; this run does F10 only, alongside an F9 task on shared compute. Heavy timing runs are separated and co-location is disclosed.
