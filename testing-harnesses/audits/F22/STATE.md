# F22 state

Status: ACTIVE (claimed 2026-12-07T07:43:34Z). Run token 3197127458708be5b53b279835460b62. Lease-until 2026-12-07T09:06:13Z (45 min, renewed every 10-15 min).
Owner: one Duet thread session (F22 only; F23/F24 start in their own sessions after F22 closes).
Parent: F21 close b965e7f646590664c27cc2aef1ed41eb63d583ab (NEGATIVE_WITH_EVIDENCE, lease released).
Audit branch audit/df-f7-f14; this directory only. No writes to research/next, main or audit/dot.

Baseline (latest closed, qualified development at claim): DF48 close 3ab035dd3ea4498716bac3b1bdce51359120dfa5,
engine zeros3.go sha256 2c18b77d45148dcc95ff3a7a5575c85df0c8bb224b739b3a9a48f72df64cc87d (fast, root-qualify,
authority both lanes, race, fuzz PASS per its close). research/next tip at claim bc1fc460 (DF49 active,
provisional only). main 2ac9caba60cc050a595cefef7b791aa718803c0e (check, not a reset target).

Capacity at claim: 4 vCPU, 15 GiB RAM, ~30 GB disk free; host Go 1.24.7 (repo pins 1.27.0); credit telemetry
unavailable. Reserve for F23 and F24.

Prior progress: none (fresh claim).
Next step: Screen+reads+maintenance+barrier control recorded; next: native presized-segment candidate patch in disposable worktree, fault tests
Pending runs: none.
