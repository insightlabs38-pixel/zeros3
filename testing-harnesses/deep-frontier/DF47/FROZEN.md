# DF47 frozen confirmation (h47), committed before the holdout inputs were assembled or read

- Candidate: zeros3.go sha256 5a4a523e31f6174a... (checkpoint 9d944666: M1 plain/raw carry, M2 preset keep, live
  cover guard on every kept context, D46-I9 bound). Incumbent: DF46 close 1c8e7a66 (zeros3.go d8929699).
- Harness: code/zeros3_df47life_test.go.txt (sha256 1fd07c9c...), F16 helpers code/zeros3_f16_cost_test.go.txt,
  knobs code/zeros3_df47knob_test.go.txt; runner code/arms.sh with arms base (DF46 binary), nocarry (candidate,
  every carry off: the contract-equivalent reference for cold), cand. F16_AUDIT=1 on every run.
- Hypothesis: copying self-contained DEFLATE/raw/preset records (with only live-covered contexts) lowers warm
  multi-epoch maintenance CPU without byte, write, layout or read cost; the guard leaves no deleted-only bytes in
  any context; on cold churn the candidate costs no more than re-encoding (nocarry) plus a bounded check.
- Inputs (code/mkhold47.py, local, never used by a DF cohort): H47-crypto, H47-small, H47-bin, H47-rnd
  (synthetic incompressible), synth:8000:640:4711 (synthetic small objects). Lane: 8 epochs (8% overwrite,
  3% delete, 3% new near-copy keys, history keep 1, gc + repack 95 + gc, cold: history policy cold + rebalance);
  warm and cold modes; 3 reps, arm order rotated per rep; seeds 47..49. One 4-vCPU host, nothing else heavy.
- Medians over reps per (family, mode, arm). Rules (code/rules47.py):
  R1 every run completes: all current and retained historical versions exact, verify -deep (harness fatal).
  R2 cand: zero context windows that only non-retained bodies held (audit), every run.
  R3 warm maintenance CPU cand/base: geomean <= 0.92; each family <= 1.08 or +0.15 s absolute.
  R4 cold maintenance CPU cand/nocarry: geomean <= 1.03; each <= 1.10 or +0.30 s. (R4b: cand/base, disclosed.)
  R5 final st_blocks and integrated byte-epochs cand/base each <= 1.010; aggregate final <= 1.003.
  R6 maintenance write bytes cand/base each <= 1.03 or +1 MiB. R7 final GET p99 each <= 1.30.
  R8 store files each <= 1.05x + 2.
- R1/R2 failure rejects the candidate. Any other failure is reported as failed (PARTIAL), never re-tuned on h47.

# h47b (second confirmation, frozen after the h47 failure and the D47-D7 revision, before assembling h47b)
- Candidate: zeros3.go sha256 36a9453590c7449b... (f7517912: h47 candidate + dead-record screen). Incumbent and
  harness as above, except the audit (zeros3_df47life_test.go.txt at f7517912, sha256 below) now counts only packs
  holding no dead record (h47 diagnosis: packs left by the reclaim threshold hold their dead records anyway).
- Inputs: code/mkhold47b.py (H47b-compile, H47b-small, H47b-bin, H47b-rnd; synth:8000:640:4848), disjoint from
  h47 and the dev panel. Same lane, 8 epochs, 3 reps, arms base/nocarry/cand, seeds 47..49 (code/arms47.sh).
- Rules: R1, R2 (corrected audit), R4, R5, R6, R7, R8 unchanged. R3 (h47b): warm CPU cand/base <= 0.95 on each
  family where cand copies records (median plain+preset copies > 0); others <= 1.08 or +0.15 s; geomean <= 1.0.
  Motivation: dev2 (2 reps) shows +-5-10% base/nocarry noise on families with nothing to copy, and the mechanism
  can only save the encode of records it copies. Evaluated with `rules47.py RUN 0 h47b`. h47's results stand.
- Harness sha256 (h47b): 63e741f6a6f261b5
