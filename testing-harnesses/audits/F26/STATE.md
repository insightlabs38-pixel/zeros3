# F26 state

Status: ACTIVE (claimed 2026-12-10T05:12:56Z). Run token 01ea565ccecb7b3fb9e29099bdffddc6.
Lease until: 2026-12-10T08:30:13Z (45 min, renewed at each checkpoint, at most every 15 min).
Owner: F26 thread session (Duet). Branch audit/f26-qualification (from audit/df-f7-f14 71678f1d), directory testing-harnesses/audits/F26 only.
Engine pin: DF63 close ed7845db (DF63_COMPLETE, root-qualify only), zeros3.go sha256 e1378436. Latest fully qualified
at claim (root + authority + authority-race): DF59 close 9fae41d3. After the claim, DF64 closed at 3089901d
(2026-12-10T05:19:54Z, 7 min after the claim) with Q2 for DF60-DF64 passing root, authority and authority-race
(3 prior-failure acks). So DF64 is now both the latest closed and the latest fully qualified engine; F26 keeps the
DF63 pin so every measurement shares one engine. The engine test patch applies at DF64 (git apply -3).
Toolchain: go1.27.0 linux/amd64 (go.mod pin), golang.org/toolchain v0.0.1-go1.27.0 via GOTOOLCHAIN, h1:fVts2HjY.

Last completed experiment: FB03 triaged: 19/60 alone in the hook lane, 0/20 without; cause 1 found
Next step: FB03 residual, holdout mutants
Done: cost map, authority probe and hook timing, GORACE A/B (rejected), coverage maps v1+v2, selector with amendments
1-3, receipts bound to source, patches/ (both apply cleanly at the pin), t1run and f26q unit tests pass.
Remaining obligations: dev M3-M5 and 12 frozen holdout mutants (queue4, /home/user/scratch/eval); DF61 historical
replay and A/A lanes aa1/aa2, tmpfs and shadow (queue4, queue5); shard interrupt/resume demo (code/shard-demo.sh);
FB03 triage (code/triage.sh); README/IDEAS/receipts; F26_COMPLETE close.
