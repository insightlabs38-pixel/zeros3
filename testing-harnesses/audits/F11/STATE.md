# F11 — Testing architecture, qualification integrity and development efficiency · STATE

- State: **active** (claimed 2026-12-03T07:12:41Z)
- Run token: `f209d3130ecc67e36ac4bb58de656660`
- Lease-until: 2026-12-03T07:57:41Z
- Audit branch base: `6e2496619e7ff0a93f32c761176511223993fc01` (DF26 close, set by the branch creator)
- Audited source (primary): `e8e86c5` (DF27 close on research/next; engine zeros3.go identical to DF27 qualified `fcc250c`, tests include the post-qualification fix `224a317`)
- main at claim: `2ac9caba60cc050a595cefef7b791aa718803c0e` (not touched)

## Completed
- Read 00_CAMPAIGN_START.md and F11_TESTING_QUALIFICATION.md in full; verified DF26 terminal close (6e24966) is an ancestor of origin/research/next and DF27 closed at e8e86c5.

## Next
- Inventory suite, CI and receipts at e8e86c5; build once and collect per-test timing; historical assertion review (part B).

## Decisions (owner away; recorded here)
- Owner runs the campaign as separate tasks; this run does F11 only, alongside an F12 task that may share compute. F7-F10 are closed and read as evidence only.
