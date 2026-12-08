# DF53 method

1. Reconcile: DF52 closed DF52_PARTIAL (804fa8ab, engine b79f37c7; pack format 2). DF51 (LZRC cold pass) and
   DF52 (framing) did not touch the optimizer's matching path; DF43's base-major trials covered rankings <=
   Candidates only (D43-I4 open), D43-I7 (apply re-indexing) and D42-I5 (nested whole reads) were open.
2. Phase A (incumbent; raw/dev): three lanes. (a) DF39 integrated synthetic workload with -cpuprofile: index
   construction 54% of process CPU, apply-phase rebuilds 24%. (b) Authentic optimizer lane (new lab
   code/zeros3_df53lab_test.go.txt): npm release histories (code/fetch53.py `dev`: lodash, moment, jquery;
   9-12 versions per file) PUT as object versions, one first-pass AuthorityOptimize per fresh process and empty
   plan cache, then reads + deep verify: long-ranking trial builds through the 48 MiB cache 21%, 405 cache builds
   for 181 records. (c) Cold LZRC pass (DF51 lab, GOROOT/src/net): parse 65%, find 29%, as DF51 measured; not
   selected (DF51 already took the exact wins there; residual is the coder itself).
   Not remeasured: nested ZW3 whole reads (D42-I5), canonical/structured paths (no route change in DF51/52).
3. Selection: the optimizer's repeated index construction is the largest measured first-pass residual that is
   removable exactly (same options/records), on both synthetic and authentic histories. Three mechanisms
   (DESIGN.md D53-D1..D3), each kept only after an outcome-digest-equal dev A/B.
4. Exactness argument per mechanism (DESIGN.md) + tests `TestDF53*` (outcome equal to controls, tampered programs,
   wrong/empty/foreign predictions, tiny prediction budget, program bounds, program budget).
5. Confirmation h53 (FROZEN.md before input): FAIL on R4 (three peak RSS 1.058). Diagnosis by ablation on three
   (post-holdout, labelled): pass-2 trials held block-wide (~85 MiB) and retained programs (~40 MiB). Revision
   D53-R1 (compact bounded pass-2 trials, unselected programs dropped at apply), dev re-check, then a fresh
   holdout h53b with new families and seeds, frozen before fetching.
6. Strict qualification on the final engine (fast, root-qualify, authority + G1, targeted race, static).
