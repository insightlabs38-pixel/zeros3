# F31 training verdicts (frozen rules applied mechanically by `code/verdict.py`; written before any held-out run)

All results measured: 126 runs, mix W, seeds 1-3, 40 s scored load after 5 s warm-up, zero drops and zero errors.
Medians over seeds; ratio = arm / INC in the same cell; progress ratio >1 is faster background work.

```
A/A read-p99 spread (INC maint R3-600, medians of 3 vs 3): 12% (39.7 vs 44.5 ms)
GOV: 1 of 6 cells <= 0.85, worst 1.11, progress >= 0.6 everywhere: True -> NOT a candidate
  maint R3-600: read-p99 ratio 1.11, progress ratio 1.01, live ratio 1.12, cpu ratio 1.0
  maint Q15-150: read-p99 ratio 1.11, progress ratio 1.01, live ratio 0.96, cpu ratio 1.02
  opt R3-600: read-p99 ratio 1.04, progress ratio 0.76, live ratio 1.06, cpu ratio 0.93
  opt Q15-150: read-p99 ratio 0.94, progress ratio 0.95, live ratio 0.97, cpu ratio 0.98
  verifydeep R3-600: read-p99 ratio 1.00, progress ratio 0.64, live ratio 0.43, cpu ratio 1.01
  verifydeep Q15-150: read-p99 ratio 0.81, progress ratio 0.75, live ratio 0.98, cpu ratio 1.03
MEM2: MT-300 opt live 0.59 (<=0.80), read-p99 1.05 (<=1.10), slice-time 1.00 (<=1.25); R3-300 opt read-p99 1.02 (<=1.10) -> ADOPTION CANDIDATE
  maint MT-300: read-p99 ratio 1.2, live ratio 1.27, rss 218 vs INC 170 MiB
  verifydeep MT-300: read-p99 ratio 1.11, live ratio 1.51, rss 224 vs INC 152 MiB
  opt R3-300: read-p99 ratio 1.02, live ratio 1.38, rss 709 vs INC 524 MiB
KW1: maint Q15-150 rp99 0.81 prog 1.02 live 0.96; maint R3-600 rp99 1.10 prog 1.0 live 1.08; opt Q15-150 rp99 1.04 prog 0.99 live 0.99; opt R3-600 rp99 1.09 prog 0.9 live 1.02
KAD: maint Q15-150 rp99 0.71 prog 1.01 live 0.92; maint R3-600 rp99 1.03 prog 0.91 live 1.08; opt Q15-150 rp99 1.11 prog 0.98 live 0.97; opt R3-600 rp99 0.98 prog 0.92 live 1.06
KDU: maint Q15-150 rp99 0.79 prog 0.75 live 0.91; maint R3-600 rp99 0.97 prog 0.66 live 1.08; opt Q15-150 rp99 0.79 prog 0.96 live 0.92; opt R3-600 rp99 1.04 prog 0.93 live 1.04
COUP: opt MT-300 rp99 0.98 prog 0.93 live 0.56; opt Q15-150 rp99 0.88 prog 0.97 live 1.28; verifydeep MT-300 rp99 0.99 prog 0.8 live 1.42; verifydeep Q15-150 rp99 0.87 prog 0.77 live 1.76
```

## Rule outcomes
- A/A (INC maint R3-600, 3 vs 3 runs): read-p99 spread 12%, under the 25% bound, so ratios are read as measured.
  Per-run read p99 still varies by up to 2x inside one cell (e.g. INC maint MT-300: 19.4/29.6/37.8 ms).
- GOV (background CPU governor): NOT an adoption candidate (1 of 6 cells <= 0.85, worst 1.11). Its one clear
  effect is deep verify under a 1.5-CPU quota (read p99 0.81, pooled 0.89) paid for with verify taking
  1.33x as long (progress 0.75); at R3-600 deep verify it is neutral on p99 (1.00) and slows verify to 0.64.
  On maint and opt it is neutral to slightly worse. Negative result.
- MEM2 (shared byte ledger, pressure mode): passes its own frozen bounds (MT-300 opt live heap 0.59,
  read p99 1.05, slice time 1.00; R3-300 opt read p99 1.02), so it formally advances to held-out. By the
  frozen trade-off rule it is a TRADE-OFF, not a win: it loses > 10% elsewhere - MT-300 maint read p99
  1.20 (pooled 3.54, one seed at 348 ms), MT-300 verifydeep read p99 1.11 and live 1.51, R3-300 opt RSS
  709 vs 524 MiB (live 1.38). Cause (measured in samples): idle nominal budget lent to caches raises the
  footprint; under the 400 MiB cgroup the extra heap displaces page cache, and cuts made under pressure
  coincide with 200-480 ms read stalls.
- Knobs: KW1 neutral/mixed; KAD wins maint Q15 (0.71) but loses opt Q15 (1.11) -> trade-off; KDU wins Q15
  (0.79/0.79) but cuts maintenance progress to 0.66-0.75 -> trade-off. COUP wins Q15 p99 (0.87/0.88) but
  raises live heap 1.28-1.76x -> trade-off.
- Memory-cgroup limit hits (memory.failcnt delta per run): 0.37-1.0 M in every MT-300 run (page-cache
  reclaim against the 400 MiB limit, all arms), <= 0.23 M elsewhere; no OOM kill in any run.

Pooled-request read latency (secondary, not a decision metric): `pooled_training.jsonl`; cell medians: `cells_training.jsonl`.
