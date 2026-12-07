# DF48 frozen confirmation (h48), committed before any holdout run

- Candidate: zeros3.go sha256 35e458c1d9c3cbb0... (checkpoint 603d429 + gofmt): mark memo (scheduled passes reuse verified
  manifest closures, rotation 8, budget 64 MiB, explicit passes read everything), lean binary-manifest analysis,
  no re-hash of record-verified bytes, gate inputs (tier policy stamp, staging due time).
  Incumbent: DF47 close 7c4bd244 (zeros3.go 470f6612). Lab binaries: base 9643e3fc4af70807..., cand 0359ec99fc0a238e... (scratch, not
  committed; rebuilt by REPRODUCE).
- Harness: code/zeros3_df48life_test.go(.txt) (sha256 7b036b4852a755fa...), runner code/h48.sh, rules code/h48_rules.py.
  The real runner's scheduled pass (maintRunner.pass: prune keep K, online pass); explicit passes at epochs 5 and 10
  through the kick path (passWith(false); the incumbent's kick runs the same pass).
- Hypothesis: reusing verified closures makes scheduled maintenance passes cheaper in CPU and allocation, at
  identical reclaim decisions, with no cost on explicit passes and a bounded resident memo.
- Inputs: fresh synthetic families never used in development (dev used fixed 1 KiB / 8 KiB random objects at
  10k-200k): small (100,000 objects, 300 B-4 KiB, keep 0), mixed (15,000, 10% 64 KiB-1.4 MiB, keep 0), versioned
  (20,000 x 2 KiB, keep 3, 6% overwrite). Seeds 4801-4803 (one per rep). 12 epochs: 1% overwrite, 0.3% delete,
  0.4% new keys; epochs 3/7/11 quiet; snapshot at 4, multipart part at 6. Labelled synthetic (scale), not a real
  deployment. 3 reps, arm order alternated per rep, one 4-vCPU host, nothing else heavy.
- Rules (medians over reps per family and arm; sums over epochs 1-12 of the given pass kind):
  R1 every run PASS: per-pass full-scan soundness, current reads by SHA-256 every 4 epochs and at the end,
     reopen, verify -deep (harness fatal).
  R2 identical work: per epoch chunks/manifests deleted, packs retired/written, bytes reclaimed and live chunk
     count equal between arms (same family and seed).
  R3 scheduled-pass CPU (user+sys) cand/base: geomean <= 0.85, each family <= 0.95.
  R4 scheduled-pass allocation cand/base each <= 0.80.
  R5 explicit-pass CPU cand/base each <= 1.10 or +50 ms.
  R6 max live heap after a pass cand/base each <= 1.30 or +64 MiB (the memo is resident; disclosed).
  R7 quiet epochs (3/7/11) CPU cand/base geomean <= 0.85.
- R1/R2 failure rejects the candidate. Any other failure is reported as failed (PARTIAL), never re-tuned on h48.

# h48b (second confirmation, frozen after h48 failed R6 and the memo layout revision, before any h48b run)
- h48 result stands (raw/h48/rules.txt): R1-R5 and R7 PASS, R6 FAIL (small: max heap 169 -> 244 MiB, +75 MiB;
  the memo held ~600 B per manifest live and a second map during each mark).
- Candidate: zeros3.go sha256 561b3d924073a816...: the same mechanism with a compact memo (index entry plus shared digest/end
  arenas; cost estimate 160 B per manifest + 40 B per chunk against the unchanged 64 MiB budget). Lab binary
  cand 561b3d92 -> h48b-cand.test 7a20fb9e...; base binary unchanged (0dbce25b...). Harness unchanged.
- Inputs: the same three family definitions with fresh seeds 4811-4813 (`H48_SEED0=4810 code/h48.sh`), never run.
- Rules R1-R7 unchanged, evaluated by code/h48_rules.py. Any failure is reported, not re-tuned.
