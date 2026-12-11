# DF73 state

- Owner token: a3c2be1115850844270fd3590f23d7e6 (recovery takeover by the DF75 odd owner; previous token 271618919fc0b5ed2b043f56ea1ca939, lease expired 2026-12-11T12:00Z, last activity 09:10Z)
- Role: recovery coordinator for the unfinished DF73/DF74 pair (integration on research/df73-74-integration), then DF75 owner
- Baseline: research/next 7f46a23d99a45afe261c205eeb7067023cfeaf32 (DF71_COMPLETE DF72_COMPLETE DF71_DF72_INTEGRATED); matches DF74 recorded baseline
- Lease: active until 2026-12-11T16:00Z (UTC) (pair/integration lease; held until the integrated close)
- Checkpoint: integration 9dc434f9c (old-build test fix); fast run (3 failures explained, 2 fixed); combined benchmark done (open 0.76-0.90x, sealed open 0.72-0.82x, GET neutral; A/A 0.87-1.06); affected regression 569 pass / 78 skip / 0 fail; authority (non-race) running.
- Remaining (current testing policy): review the combined diff, representative combined benchmark vs 7f46a23d9, validate.sh fast, affected-subsystem regression, validate.sh authority (non-race) once; publish research/next; close DF73/DF74.
