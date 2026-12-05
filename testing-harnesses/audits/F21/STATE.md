# F21 state

Status: ACTIVE, step 1 measured (claim 2026-12-05T10:26Z). Run token 37949924b5d7ded18b47c1dbdeb029c1.
Lease-until 2026-12-05T11:32:41Z. Source pin a87a40f (DF39 close); audit branch audit/df-f7-f14, this directory only.
Parent: F20 close 3430fd26 (F21_GATE.md: GO, narrow, falsification first).

Step-1 rules: STEP1_RULES.md, committed at 13e8a978 (10:35:20Z) before the first tarball fetch (its text says
"about 10:38Z"; the commit time is the record).

Step 1 result (96 arrivals, all read back exact, 55,316 objects): clause 1 S = 3.80% of changed bytes (not below
1%); clause 2 B = -0.29 GiB-months, dCPU = +0.124 CPU-h, V(r) < 0 at every r in the panel: NEGATIVE by the frozen
rule. Reservoir store larger after the arrival in 96 of 96. Payload-only measure agrees.

Running (exploratory, labelled): LZMA cross-check of the bound (code/lzma_bound.py); optimize -profile archive
sensitivity (F21_OPT_ARGS). Then close per the gate: nothing beyond step 1 is built.

Capacity at claim: 21 GB disk free, 14 GB RAM available, 4 vCPU; credit telemetry unavailable. No F21 lease on the
branch at claim; DF40 active on research/next (fa57fbe5); DF41-44 not closed, so the baseline is a87a40f.
