# F8 — Remote storage, durability and lifecycle · STATE

- State: **active** (claim)
- Run token: `92c7247e7380165e240a755d02025de9`
- Lease until: 2026-12-03T05:40:28Z (45 min, renewed every 10–15 min while active)
- Claimed: 2026-12-03T04:55:28Z
- Audit branch base: `6e2496619e7ff0a93f32c761176511223993fc01` (DF26 close: DF26_EFFECTIVE on research/next)
- Audited source (primary): `a477f50` (DF26 tested engine; no `*.go` change to 6e24966)
- main at claim: `2ac9caba60cc050a595cefef7b791aa718803c0e` (unchanged, not touched)

## Completed
- Read 00_CAMPAIGN_START.md and F8_REMOTE_LIFECYCLE.md in full; verified DF26 terminal close and report on origin/research/next.

## Next
- A: trace remote lifecycle state machine at a477f50.

## Decisions (owner away; recorded here)
- Owner runs F7 and F8 as separate parallel tasks; this run does F8 only and does not take another audit after F8.
