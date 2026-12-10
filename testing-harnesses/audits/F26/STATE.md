# F26 state

Status: ACTIVE (claimed 2026-12-10T05:12:56Z). Run token 01ea565ccecb7b3fb9e29099bdffddc6.
Lease until: 2026-12-10T14:27:43Z (45 min, renewed at each checkpoint, at most every 15 min).
Owner: F26 thread session (Duet). Branch audit/f26-qualification (from audit/df-f7-f14 71678f1d), directory testing-harnesses/audits/F26 only.
Engine pin: DF63 close ed7845db (DF63_COMPLETE, root-qualify only), zeros3.go sha256 e1378436. Latest fully qualified
at claim (root + authority + authority-race): DF59 close 9fae41d3. After the claim, DF64 closed at 3089901d
(2026-12-10T05:19:54Z, 7 min after the claim) with Q2 for DF60-DF64 passing root, authority and authority-race
(3 prior-failure acks). So DF64 is now both the latest closed and the latest fully qualified engine; F26 keeps the
DF63 pin so every measurement shares one engine. The engine test patch applies at DF64 (git apply -3).
Toolchain: go1.27.0 linux/amd64 (go.mod pin), golang.org/toolchain v0.0.1-go1.27.0 via GOTOOLCHAIN, h1:fVts2HjY.

Last completed experiment: P3 triage
Next step: persistence-loss and B4 triage, C1 comparison, race probe
Done: cost map, authority probe and hook timing, GORACE A/B (rejected), coverage maps, C1 with amendments 1-6,
receipts bound to source, patches/ (apply at the pin), runner and selector unit tests, dev set, holdout 1 (12
mutants, 0 C1 misses), post-hoc C1+ frozen at 3a7166746, lanes aa1/aa2/tmpfs/shadow, DF61 replay, DF63 selection,
shard interrupt/resume demo, FB03 triage, null mutant control (0 failures).
Remaining obligations (scratch queues in /home/user/scratch/eval, log queue.log): holdout 2 G01-G12 under C1+
(queue9, results eval/holdout2); triage reruns P3 heap fault, persistence-loss tmpfs/disk, B4 shadow (queue10-12);
corrected race probe on the DF64 race-lane passing tests (queue13); README verdict and tables, raw/receipts.tsv;
F26_COMPLETE close and lease release. Not closed: no completion marker exists yet.
