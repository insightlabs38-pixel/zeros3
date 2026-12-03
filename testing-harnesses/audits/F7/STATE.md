# F7 state

- Audit: F7 — Content integrity, cache trust and representation authority
- State: active (claim)
- Run token: fcbfa12325de7be975630fef56d72c17
- Lease until: 2026-12-03T05:41:00Z (45 min; renew every 10–15 min)
- Audit branch base: 6e2496619e7ff0a93f32c761176511223993fc01 (DF26 close: DF26_EFFECTIVE on research/next)
- Primary source pin: 6e24966 (zeros3.go identical to DF26 tested engine a477f50; later DF26 commits are report-only)
- Branch created by this run from DF26 close (no audit/df-f7-f14 existed on origin at 2026-12-03T04:55Z).

## Decisions (owner away; recorded here)

- Coordinator assigned this execution F7 only; F8 runs in a separate task. This run will not claim another audit.
- DF26 is closed (6e24966), so the DF26 gate is satisfied; no polling needed.

## Completed

- Claim.

## Next

- Trust-chain trace (A), DF24 stale verified-content reproduction (B), format/exactness challenges (C).
