# F26 state

Status: ACTIVE (claimed 2026-12-10T05:12:56Z). Run token 01ea565ccecb7b3fb9e29099bdffddc6.
Lease until: 2026-12-10T06:30:20Z (45 min, renewed at each checkpoint, at most every 15 min).
Owner: F26 thread session (Duet). Branch audit/f26-qualification (from audit/df-f7-f14 71678f1d), directory testing-harnesses/audits/F26 only.
Engine pin: DF63 close ed7845db (DF63_COMPLETE, root-qualify only), zeros3.go sha256 e1378436. Latest fully qualified
(root + authority + authority-race): DF59 close 9fae41d3. research/next at claim ab26bde9 (DF64 active, read only).
Toolchain: go1.27.0 linux/amd64 (go.mod pin), golang.org/toolchain v0.0.1-go1.27.0 via GOTOOLCHAIN, h1:fVts2HjY.

Last completed experiment: f26q static selector (hook-conditional 52 tests, kill-opaque 63 tests) and t1run v5 identity patch (GORACE, scratch fs, -cover); root lane is CPU-bound (DF64: 2061 cpu-s in 540 s on 4 CPUs), not critical-path bound; no hardware PMU
Next step: finish authority probe; coverage map run
Remaining obligations: probe classification; coverage map + impact selector replay; runner receipts/shards/resume;
GORACE and tmpfs A/B with A/A; hook-cost reduction; pre-registered holdout, mutants and historical regressions;
README/IDEAS/receipts; F26_COMPLETE close.
