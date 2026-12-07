# DF51 frozen confirmation h51 (written before any h51 input was generated or run)

## Identities
- Incumbent (base): research/next 75e1846b, zeros3.go sha256 de677b0e (DF50 close).
- Candidate (cand): zeros3.go sha256 a9881da245d5d051 = D51-D1 literal-price memo and lazy node reset, D51-D2
  probe-coding reuse, D51-D3 staged trials (stage 0 every 4th probe block, >= 8 blocks, slack 1/32).
- Lab harness `code/zeros3_df51lzrc_test.go.txt` sha256 69fc0431 (TestDF51ColdLab; base copy omits the two
  cand-only regret tests), lifecycle harness DF47 `zeros3_df47life_test.go.txt` + `zeros3_f16_cost_test.go.txt`
  unchanged, knob file `code/zeros3_df51knob_test.go.txt` (DF47 arms only). Go 1.27.0, same host, 4 vCPU.
- Inputs: `code/mkhold51.py` (sha256 dc1e95bd) -> `manifest-h51.tsv`; local authentic sources no DF cohort used
  (GOROOT src/runtime top level, /usr/lib/python3.13, /usr/share/perl5, /usr/share/i18n/locales, five /usr/bin
  ELF files) plus labeled synthetic H51-ndjson, H51-rnd (seed 5151) and synth:3000:1500:5151.

## Lanes
- L1 first cold pass: TestDF51ColdLab (store every file, current -> cold, compressing rebalance, exact reads by
  SHA-256 and verify -deep in the test). Families H51-runtime, H51-py, H51-perl, H51-locale, H51-bin,
  H51-ndjson, H51-rnd. 5 reps, base/cand alternating, order flipped each rep (`code/coldab.sh`). Metric: process
  CPU (user+sys) of the rebalance; median per family. Bytes: allocated st_blocks of pack files; cold pack hash.
- L2 churn: DF47 TestDF47Epochs, F16_COLD=1, 8 epochs (overwrite 8%, delete 3%, add 3%, prune keep 1, gc +
  repack 95% + rebalance + gc), exact current and historical reads and verify -deep at the end. Families
  H51-runtime, H51-py, H51-perl, H51-ndjson, synth:3000:1500:5151, H51-rnd. 2 reps (seeds 5151, 5152), base/cand
  order flipped per rep (`code/churnab.sh`). Metric: maint_cpu_s, final alloc, byte_epochs.

## Rules (decision metrics)
- R1 exactness: every L1 and L2 run passes its oracle (no FAIL line); any failure fails the batch.
- R2 first cold CPU: geomean of cand/base medians over the six compressible L1 families <= 0.92; each <= 1.03;
  H51-rnd (control) <= 1.05.
- R3 first cold bytes: each L1 family cand/base allocated bytes <= 1.005. Families with distinct cold pack hashes
  are reported and attributed (only D51-D3 may change a choice).
- R4 churn CPU: geomean of per-family mean cand/base maint CPU <= 0.95; each family <= 1.05.
- R5 churn bytes: each family final alloc <= 1.010 and byte-time <= 1.005; aggregate byte-time <= 1.002.
- R6 determinism: the candidate's cold pack hash is the same in every L1 rep of a family.
- R7 first cold wall: geomean cand/base medians <= 1.05 (disclosed tail of the staged design).
Noise basis (dev6/dev7, `raw/`): single-run CPU varies 10-30% on this host; dev medians 0.81-0.94 (L1),
0.76-0.83 (L2). No rule is changed after any h51 run; a revised candidate needs a new holdout.
