# DF53 frozen confirmation h53 (written before any h53 input was fetched or run)

- Incumbent: research/next 804fa8ab (DF52 close), zeros3.go b79f37c7. Candidate: zeros3.go ab52d650 (commit carrying this file).
- Hypothesis: the optimizer's first pass rebuilds anchor indexes it already built (apply re-matching, long-ranking
  trials through the 48 MiB cache, union trials after verification); removing them cuts first-pass CPU without
  changing any published record, store byte or warm pass.
- Holdout (code/fetch53.py set `holdout`, never fetched before this commit): npm release histories of three
  (0.150-0.161, build/ files >= 64 KiB), vue (2.6.5-2.6.14, >= 48 KiB), chart.js (3.3-3.9, >= 32 KiB), d3
  (7.0-7.8, >= 32 KiB), handlebars (4.1-4.7, >= 16 KiB); one family per lab run. Synthetic DF39 lanes (labelled
  synthetic): seeds 5301,1 5302,1 5303,2; 5304,1 at GOMAXPROCS=1; 5305,1 at GOMEMLIMIT=400MiB (all unseen).
- Procedure: code/h53.sh, 3 repetitions, arm order alternating per repetition, idle 4 vCPU host, fresh process and
  empty plan cache per run (first pass); each lab run then reopens the store and runs a second (warm) pass.
- Metrics: lab `cpu`/`wall` = user+sys / wall of the AuthorityOptimize call; process peak RSS (ru_maxrss);
  store = all store bytes after the pass; synthetic lanes = process user+sys (DF43 run1.py). Medians per family.
- Rules (code/rules53.py; any FAIL fails the confirmation; no rule changes after the first h53 input):
  - R1 exactness: identical authority outcome digest (records, forms, bases, pieces) base vs cand in every family and
    lane, first and warm pass; every lab run PASSes current reads and deep verify; no failed option.
  - R2 first-pass optimize CPU: geomean of family ratios <= 0.90, each <= 1.03.
  - R3 first-pass optimize wall: geomean <= 0.95, each <= 1.05.
  - R4 peak RSS: every family/lane ratio <= 1.05, geomean <= 1.00.
  - R5 synthetic lanes process CPU: geomean <= 0.95, each <= 1.03.
  - R6 store bytes: every family |ratio - 1| <= 0.002.
  - R7 warm second pass CPU: every family ratio <= 1.05.
- Noise basis: dev (lodash/moment/jquery, DF39 seed 1) cand/base CPU 0.73-0.79, run-to-run spread about +-5%.
