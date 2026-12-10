# F27 state

Status: ACTIVE (claimed 2026-12-10T14:24Z). Run token 4dbaca53bde8f78f649c33dab8c05200.
Lease until: 2026-12-10T16:57:32Z (45 min, renewed at each checkpoint).
Owner: F27 thread session (Duet). Branch audit/f27-consolidation (from audit/df-f7-f14 71678f1d), directory testing-harnesses/audits/F27 only.
Engine pin: research/next 097a411a (DF65_COMPLETE DF66_COMPLETE DF65_DF66_INTEGRATED), zeros3.go sha256 971ed414.
Integration qualification at that pin: validate.sh fast, joint regression, targeted race, static; strict root, authority
and authority-race lanes not run. Latest fully qualified engine (root + authority + authority-race): DF64 close 3089901d.
research/df67 is active (DF67_READY cd30dac2, not used). main, research/next, audit/dot, audit/df-f7-f14 and F26's branch are read only.
Toolchain: go1.27.5 linux/amd64 via GOTOOLCHAIN (go.mod pins go 1.27.0).

Last completed experiment: root-qualify on P1+P2+P3 (15:14-15:25Z), fast lane per patch (15:27-15:39Z).
Done so far: static inventory and dead set (raw/inventory), coverage in three writer modes (raw/coverage), mode drift lanes
(raw/lanes), A/B (raw/ab), patches P1-P4 (each applies to 097a411a alone; source map and producer table regenerated in each).
Qualification so far (raw/qual): validate.sh fast PASS on P1, P2, P3 each and on P1+P2+P3 (142 s). root-qualify full strict
on P1+P2+P3: 2144 pass, 259 skip, 0 test failures, exit 1 on one unexpected skip (TestDF65Phases: pin skip-policy has no
DF65 entry). P4: its test fails on the pin and passes patched; J1 journal/crash/recovery tests pass patched (549 s);
J2 comparison against the pin running.
Next step: J2 comparison for P4, fast lane on P4, txn live read-only refusal probe, then close.
