# DF49 frozen confirmation (h49), committed before any h49 run

- Candidate: zeros3.go sha256 2c897166f626d967... (live graph D49-D1, kept proof work D49-D2, incremental pack
  usage D49-D3, explicit-pass audit D49-D4, snapshot deletion by kept roots D49-D5, 8-slot pack handle cache
  D49-D6), tests zeros3_df49_test.go fbc04a308aa20a63.... Incumbent: DF48 close 3ab035dd (zeros3.go 2c18b77d,
  DF48 mark memo). Lab binaries (scratch, rebuilt by REPRODUCE): cand 339501d9c53540fb... (tag `df49life`),
  base 82f6ff08427e268a... (worktree of 3ab035dd, tags `df49life df49base`).
- Harness: code/zeros3_df49life_test.go.txt (f2fca0dbd0225e79...), hooks code/zeros3_df49life_{base,cand}_test.go.txt,
  runner code/h49.sh (ca01013c186a86bb..., default H49_REPS=3), rules code/h49_rules.py (0210d8cd1e650c7d...).
  The real runner's scheduled pass (maintRunner.pass: prune keep K, online pass) and kick pass (passWith(false)).
- Hypothesis: with the live graph, a low-change scheduled pass costs a fraction of the incumbent's (proportional
  to changes plus the kept 1/8 rotation), with identical decisions, without costing more over a trace that
  includes a restart, a snapshot deletion and a bulk rewrite, with no explicit-pass or resident-heap regression.
- Inputs: synthetic families never run before (dev used seeds 4981 and 4991-4993 of these families, and fixed
  1 KiB objects at 200k): tiny (150,000 objects, 200 B-3.2 KiB, keep 0), media (10,000, 15% 128 KiB-2 MiB, else
  1-6 KiB, keep 0), history (24,000 x 1-3 KiB, keep 2, 5% overwrite). Seeds 4901-4903 (one per rep). Epochs
  1-14: 0.5% overwrite, 0.2% delete, 0.3% new keys; quiet 2/6/10; snapshot of p0/ (1/16 of keys) at 3, deleted at
  9; multipart part at 5, completed at 7; process restart before 8; explicit passes at 4 and 11; 35% rewrite at
  12. Classes: low = scheduled epochs 1-3, 5-7, 10, 13, 14; heavy = 8, 9, 12. Labelled synthetic (scale), not a
  real deployment. 3 reps, arm order alternated per rep, one 4-vCPU host, nothing else heavy.
- Rules (medians over reps per family and arm of per-class sums; evaluated by code/h49_rules.py unchanged):
  R1 every run PASS: full scan sound after every pass, candidate graph == from-scratch oracle (exact counts) after
     every pass, reads by SHA-256 every 4 epochs, after the restart and at the end, reopen, verify -deep.
  R2 identical decisions per epoch: chunks/manifests deleted, packs retired/written, live chunk count equal;
     bytes reclaimed within 0.001% or 4 KiB (the incumbent against itself, same seed, differs by 18 B).
  R3 low-change scheduled CPU cand/base geomean <= 0.60, each family <= 0.80.
  R4 low-change scheduled allocation cand/base each <= 0.70.
  R5 all scheduled passes (epochs 1-14, heavy included) CPU cand/base each <= 1.00.
  R6 explicit CPU cand/base each <= 1.10 or +50 ms.
  R7 heavy epochs CPU cand/base each <= 1.50 (restart rebuild disclosed).
  R8 max live heap after a pass cand/base each <= 1.30 or +64 MiB.
  R9 mechanism engaged: >= 90% of the candidate's low-change passes mark by delta, per family.
  R10 scale: tiny (150k objects) low-change scheduled CPU cand/base <= 0.45.
- R1/R2 failure rejects the candidate. Any other failure is reported as failed (PARTIAL), never re-tuned on h49.
- Dev calibration (seed 4981, one rep, `raw/phaseB/h49dev-4981`): low CPU 0.317 / 0.689 / 0.496 (tiny/media/
  history), all scheduled 0.542 / 0.921 / 0.642, explicit 1.05 / 0.92 / 0.99, heavy 0.95 / 1.37 / 0.88.
