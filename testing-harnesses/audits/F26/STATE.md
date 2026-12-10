# F26 state

Status: COMPLETE (F26_COMPLETE). Claimed 2026-12-10T05:12:56Z. Run token 01ea565ccecb7b3fb9e29099bdffddc6.
Lease until: 2026-12-10T14:46:25Z (45 min, renewed at each checkpoint, at most every 15 min).
Owner: F26 thread session (Duet). Branch audit/f26-qualification (from audit/df-f7-f14 71678f1d), directory testing-harnesses/audits/F26 only.
Engine pin: DF63 close ed7845db (DF63_COMPLETE, root-qualify only), zeros3.go sha256 e1378436. Latest fully qualified
at claim (root + authority + authority-race): DF59 close 9fae41d3. After the claim, DF64 closed at 3089901d
(2026-12-10T05:19:54Z, 7 min after the claim) with Q2 for DF60-DF64 passing root, authority and authority-race
(3 prior-failure acks). So DF64 is now both the latest closed and the latest fully qualified engine; F26 keeps the
DF63 pin so every measurement shares one engine. The engine test patch applies at DF64 (git apply -3).
Toolchain: go1.27.0 linux/amd64 (go.mod pin), golang.org/toolchain v0.0.1-go1.27.0 via GOTOOLCHAIN, h1:fVts2HjY.

Last completed experiment: race relevance probe; close
Next step: none in this run; ranked follow-ups in IDEAS.md
Done: cost map, authority probe and hook timing, GORACE A/B (rejected), coverage maps, C1 with amendments 1-6,
receipts bound to source, patches/ (both apply at the pin; t1run and f26q tests pass at close), dev set, holdout 1
(C1: 0 misses), holdout 2 (C1+: 0 misses), plain C1 vs C1+ on holdout-2 heads, null mutant, lanes aa1/aa2/tmpfs/
shadow, DF61 replay, DF63 selection, shard demo, triage (FB03, P3, persistence-loss, B4), race relevance probe,
raw/receipts.tsv (55 runs). Remaining obligations: none. Not done by design: holdout mutants were not run through
the hook lanes (pre-registered as too costly), so authority and race savings are modeled.
