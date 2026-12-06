# DF46 frozen rules (committed before the h46 fetch; no h46 byte has been read)

- Incumbent: DF45 engine 04e574d7 (`zeros3.go` 788574f6). Candidate: `zeros3.go` e657099830ee93ac (M1 packLead order, M2 cold
  carry: keepDict + transport + families). Arms: base, m1 (candidate, cold carry off), cand.
- Harness: `code/zeros3_f16_cost_test.go.txt` (+ DF44 preset file, `code/zeros3_df46knob_test.go.txt`), lifecycle
  lane F16_LIFE=1 (METHOD step 3), F16_VERIFY=1, traces after cold and each round. Runner `code/abc.sh`, 3 reps,
  rotated arm order; one 4-vCPU host, nothing else running.
- Holdout h46 (`code/fetch_df46.py h46`; packages never fetched by any DF, F-audit or Dot cohort):
  H46-tz moment-timezone 0.5.40/43/45/46 (all files; text across versions), H46-ebin esbuild-linux-64
  0.15.16/17/18 bin/esbuild (binary history, one key), H46-font @fontsource/noto-sans 5.1.0 (woff/woff2:
  incompressible small, negative control), H46-dfz date-fns-tz 3.2.0 (small JS), H46-rnd random 6 MiB (seed
  4646), synth:20000:768:4646.
- Medians over 3 reps; CPU = getrusage user+sys of the step. Rules (`code/rules46.py`):
  - R1 every lane completes; every GET exact by SHA-256 and verify -deep clean at every stage (all arms).
  - R2 cand cold packs (after first cold placement and after round 2) are the same file digests in every rep.
  - R3 repeat cold maintenance CPU (round 1 + round 2: gc, repack, gc), families with base >= 0.5 s:
    cand/base geomean <= 0.50 and each <= 0.80.
  - R4 allocated store bytes after round 2: each family <= 1.010, aggregate <= 1.002.
  - R5 first cold placement CPU, families with base >= 0.5 s: geomean <= 1.05, each <= 1.20 (dev noise +-7%).
  - R6 allocated bytes after first cold: each <= 1.010, aggregate <= 1.005.
  - R7 GET p50 after round 2: geomean <= 1.10.
  - R8 cold pack files after round 2: cand <= base + 2 per family.
  - R9 maintenance CPU (DF44 small-record path), families with base >= 0.2 s: geomean <= 1.10.
  - R10 unchanged rebalance after round 2: cand <= 1.25 x base + 0.05 s per family.
- Thresholds from the dev panel (`raw/dev/dev-rules.txt`, 3 reps; R2 not measured there: traces were added after).
  Changes after this commit are labeled post-holdout and do not alter these rules.
