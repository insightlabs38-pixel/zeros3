# F27 state

Status: ACTIVE (claimed 2026-12-10T14:24Z). Run token 4dbaca53bde8f78f649c33dab8c05200.
Lease until: 2026-12-10T16:21:19Z (45 min, renewed at each checkpoint).
Owner: F27 thread session (Duet). Branch audit/f27-consolidation (from audit/df-f7-f14 71678f1d), directory testing-harnesses/audits/F27 only.
Engine pin: research/next 097a411a (DF65_COMPLETE DF66_COMPLETE DF65_DF66_INTEGRATED), zeros3.go sha256 971ed414.
Integration qualification at that pin: validate.sh fast, joint regression, targeted race, static; strict root, authority
and authority-race lanes not run. Latest fully qualified engine (root + authority + authority-race): DF64 close 3089901d.
research/df67 is active (DF67_READY cd30dac2, not used). main, research/next, audit/dot, audit/df-f7-f14 and F26's branch are read only.
Toolchain: go1.27.5 linux/amd64 via GOTOOLCHAIN (go.mod pins go 1.27.0).

Last completed experiment: publication-path A/B (split, txn, j2, loose; 4 cohorts x 3 reps, rules in raw/ab-prereg.md), 15:08-15:10Z.
Done so far: static inventory and dead set (raw/inventory), coverage in three writer modes (raw/coverage), mode drift lanes
(raw/lanes), A/B (raw/ab), patches P1 dead code, P2 txn-inapplicable report, P3 stats open-segment accounting (each applies
to 097a411a alone; generated source map and producer table regenerated in each).
Qualification so far: validate.sh fast PASS on the combined tree (P1+P2+P3, 142 s). root-qualify on the combined tree
running since 15:14Z (evidence will be raw/qual/).
Next step: finish root-qualify, fast per patch, then measure the txn live read-only refusal rate on a quiet machine.
