# F22 state

Status: CLOSED, COMPLETE (2026-12-07T08:55Z). Lease released. Run token
3197127458708be5b53b279835460b62. Audit branch audit/df-f7-f14, this directory only. No writes to
research/next, main or audit/dot; no PRs.
Parent: F21 close b965e7f646590664c27cc2aef1ed41eb63d583ab (NEGATIVE_WITH_EVIDENCE).

Source pin: DF48 close 3ab035dd3ea4498716bac3b1bdce51359120dfa5, zeros3.go sha256
2c18b77d45148dcc95ff3a7a5575c85df0c8bb224b739b3a9a48f72df64cc87d. DF49 stayed active for the whole run
(research/next bc1fc460 at claim, 41bd40c9 at 08:51Z); main 2ac9caba unchanged. Go toolchain go1.27.0 was
auto-downloaded by the go command at 07:43Z (host had 1.24.7).

Holdout: HOLDOUT.md committed at d18c6d71 (08:35:17Z); evaluator code/holdout_eval.py and dev results at
dbb2e484 (08:43:15Z); holdout lanes ran 08:43:29-08:45Z. Outcome: H1-H4, H6, H7 PASS; H5 FAIL. P1 is DEEPEN.
Exploratory lanes after the holdout are labelled as such (raw/latency, raw/holdout/barrier-l3x-exploratory.jsonl).

Result: 14 findings (no CRITICAL or HIGH), 16 ideas, 13 handoff items (F23, F24, owner, DF52, DF49 recheck).
NOT RUN: full root suite, root-qualify, authority lanes, fuzz, power-loss replay, slow-flush emulation,
online maintenance interference, network lanes, open/replay at scale.

Next: F23 in its own thread (I/O overlap, staging vs network), then F24 (publication cuts, fault
classes, resource failures). Capacity left on this host: ~26 GB disk; no runs pending.
