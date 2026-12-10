# F27 state

Status: F27_COMPLETE (claimed 2026-12-10T14:24Z, closed 2026-12-10T16:39Z). Run token 4dbaca53bde8f78f649c33dab8c05200.
Lease until: released at close.
Owner: none (released). Was: F27 thread session (Duet). Branch audit/f27-consolidation (from audit/df-f7-f14 71678f1d), directory testing-harnesses/audits/F27 only.
Engine pin: research/next 097a411a (DF65_COMPLETE DF66_COMPLETE DF65_DF66_INTEGRATED), zeros3.go sha256 971ed414.
Integration qualification at that pin: validate.sh fast, joint regression, targeted race, static; strict root, authority
and authority-race lanes not run. Latest fully qualified engine (root + authority + authority-race): DF64 close 3089901d.
research/df67 is active (DF67_READY cd30dac2, not used). main, research/next, audit/dot, audit/df-f7-f14 and F26's branch are read only.
Toolchain: go1.27.5 linux/amd64 via GOTOOLCHAIN (go.mod pins go 1.27.0).

Last completed experiment: root-qualify on P1-P5 together (see Qualification). Before it: pre-registered
maintenance follow-up (raw/maint-prereg.md, pushed c427342a before the first run, 16:14-16:23Z) and post-hoc full repack.

Done: static inventory and dead set (raw/inventory), coverage in three writer modes (raw/coverage), mode drift lanes
(raw/lanes), publication A/B (raw/ab), txn live read-only refusal rate (raw/ro-live-shared-open.txt), maintenance
follow-up (raw/maint), patches P1-P5 (patches/; each applies to 097a411a alone).

Qualification (raw/qual): validate.sh fast PASS on each of P1-P5 alone and on P1-P3, P1-P4, P1-P5 together.
root-qualify full strict: P1-P3 2144 pass / 259 skip / 0 failures; P1-P4 2145 / 259 / 0; P1-P5 2145 / 259 / 0.
Every run exits 1 on one unexpected skip, TestDF65Phases: the pin's skip-policy.tsv has no DF65 entry (pin debt,
not caused by the patches). P4 J2-mode comparison: identical outcomes to the pin on 181 tests plus its own.
Not run: authority and authority-race lanes, race detector on the patches, any lane under ZEROS3_PUBLICATION=txn
beyond the drift lane.

Unfinished obligations (for a DF, not for F27): compat decision on P4; paired DFs for R1 (txn), R2 (J2 cursor port),
R4 (ZMF3 on journal primitives), R11 (deferred compression); skip-policy entry for TestDF65Phases.
Modeled, not measured: R4's 94 B/object saving. Observed only: R8 (cache budgets), R9 (knobs), R10 (pools).
