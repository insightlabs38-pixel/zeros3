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

## h46 outcome and the revised candidate (labeled post-holdout; h46 is now development data)
- h46 (`raw/h46/rules.txt`): R1-R3, R5-R10 PASS (R3 0.164); **R4 FAIL** (aggregate 1.0027; H46-ebin 1.0164: a
  binary history down to half its source pack kept a dictionary sized for three versions). Receipts retained.
- Revision (D46-D7): a family keeps its dictionary outright only when its live logical bytes exceed 3/5 of its
  source packs' logical bytes; otherwise the DF33 trials run with the source dictionary as a candidate credited
  1/200 of the family's stored bytes. Dev re-run (`raw/dev3`): H46-ebin bytes 0.997x of base after round 2.

## h46b (frozen before its fetch; rules R1-R10 above unchanged, same harness and runner, 3 reps)
- Candidate `zeros3.go` da564a43ddaee043. Families: H46b-cjs core-js-compat 3.34.0/3.35.1/3.36.1/3.37.1/3.38.1/3.39.0 (all
  files: JSON/JS data history), H46b-biome @biomejs/cli-linux-x64 1.9.2/1.9.3/1.9.4 package/biome (binary
  history, one key), H46b-roboto @fontsource/roboto 5.1.0 (negative control), H46b-rnd random 6 MiB (seed 4647),
  synth:20000:768:4647. Fetch: `code/fetch_df46.py OUT h46b`.
