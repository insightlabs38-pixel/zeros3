# F12 — Engine architecture, technical debt and implementation quality · STATE

- State: **active** (claimed 2026-12-03T07:12:59Z)
- Run token: `a5bf3ac5c9db507d3b14c6a954edc852`
- Lease-until: 2026-12-03T07:57:59Z
- Audit branch base: `6e2496619e7ff0a93f32c761176511223993fc01` (DF26 close: DF26_EFFECTIVE on research/next)
- Audited source (primary): `e8e86c5` (DF27 close: DF27_SCHEDULER_EFFECTIVE; engine zeros3.go identical to the qualified `fcc250c`)
- main at claim: `2ac9caba60cc050a595cefef7b791aa718803c0e` (not touched)

## Completed
- Read 00_CAMPAIGN_START.md and F12_ENGINE_ARCHITECTURE.md in full; verified DF26 terminal close (6e24966) and DF27 terminal close (e8e86c5) on origin/research/next.

## Next
- Source map of ingest, CAS locator, pack codec/reader, authority/delta, optimizer cache/policy, maintenance, remote and the DF27 scheduler at e8e86c5; duplicate-mechanism inventory; targeted scaling/lifecycle probes.

## Decisions (owner away; recorded here)
- Owner runs the campaign as separate tasks; this run does F12 only, alongside an F11 task on shared compute. Heavy timing runs are kept separate and co-location is disclosed.
