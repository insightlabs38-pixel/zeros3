# DF66 state

- Owner token: fe80c901c81cfe2e2ed0fce072fdccdc
- Owner: DF65 integration owner, recovering DF66 (no DF66 session or routine was scheduled: the DF65+66 routine started one session, 2026-12-10T05:34Z)
- Baseline: research/next 3089901d (DF64 close: DF64_COMPLETE); engine zeros3.go 72712a95…
- Lease: released
- Status: closed, DF66_COMPLETE (integrated with DF65; see DF65/STATE.md)
- Candidate: DF66_READY ba3a7b49 (code 329939f5, engine 82a2b00a…): validate-only manifest decode for LIST creation time, allocation-free chunk-list identity, exact encoder sizing. Canonical bytes, acceptance and error text unchanged.
- Qualification: focused 497 tests, golden encoder vectors, differential + 60 s fuzz, static (raw/); joint qualification on the integrated engine in DF65/raw/integration/.
- Next: handoffs D66-Z (ZMF3 in a format milestone), D66-H, D66-R, D66-J, D66-L in IDEAS.md
