# DF66 state

- Owner token: fe80c901c81cfe2e2ed0fce072fdccdc
- Owner: DF65 integration owner, recovering DF66 (no DF66 session or routine was scheduled: the DF65+66 routine started one session, 2026-12-10T05:34Z)
- Baseline: research/next 3089901d (DF64 close: DF64_COMPLETE); engine zeros3.go 72712a95…
- Lease until: 2026-12-10T09:20Z (UTC); development lease released at READY
- Status: DF66_READY. Candidate: research/df66 at the commit carrying this line (code as of 329939f54; engine zeros3.go 82a2b00a…)
- Changes: validate-only binary manifest decode for LIST creation time; allocation-free chunk-list identity for ≤ 32 rows; exact encoder sizing and stack time text. Canonical bytes, acceptance and error text unchanged (golden + differential + 60 s fuzz). Source map and rgProducerSource regenerated; producer sums unchanged.
- Results: LIST/1000 allocations −45%, bytes −24%, wall within/below A/A; created-at decode −49 to −68%, 0 allocations; metadata-heavy encode −64%.
- Qualification: focused 497 tests PASS (raw/qual-focused.txt), static PASS (raw/static.txt). No ownership/concurrency change: no race lane.
- Limits/risks: LIST of legacy JSON manifests is unchanged (D66-J). Integration touches only section 5 of zeros3.go plus a DF57 test helper; DF65 touches packSink/pack publication only.
- Remaining: none for DF66; integration by the DF65 owner
