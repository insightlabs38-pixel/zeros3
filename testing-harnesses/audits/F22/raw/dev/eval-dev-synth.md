# dev-synth: frozen holdout evaluation

| arm | lane | bytes/PUT (median) | reps | flushes/PUT | p50 ms | acked |
|---|---|---|---|---|---|---|
| A | c1 | 19534 | 19534, 19534, 19532 | 2.0090 | 0.782 | [2000, 2000, 2000] |
| B | c1 | 15993 | 16019, 15993, 15954 | 2.0090 | 0.735 | [2000, 2000, 2000] |
| C | c1 | 19536 | 19536, 19532, 19538 | 2.0090 | 0.800 | [2000, 2000, 2000] |
| A | c16 | 6394 | 6423, 6394, 6388 | 0.4940 | 1.923 | [2000, 2000, 2000] |
| B | c16 | 5552 | 5538, 5552, 5579 | 0.5120 | 2.058 | [2000, 2000, 2000] |
| C | c16 | 6357 | 6357, 6400, 6187 | 0.4910 | 1.921 | [2000, 2000, 2000] |

L3 -rec (A/L1 segment bytes per PUT, median): 1393

- H1: PASS: B/A L1 bytes/PUT = 15993/19534 = 0.8187 (<= 0.90)
- H2: PASS: C/A L1 bytes/PUT = 19536/19534 = 1.0001 (within +-3%)
- H3: PASS: B/A L2 bytes/PUT = 5552/6394 = 0.8684 (<= 1.03)
- H4: PASS: B/A L1 flushes/PUT = 2.0090/2.0090 = 1.0000 (within +-5%)
- H5: PASS: B/A L1 p50 = 0.735/0.782 ms = 0.9407 (<= 1.05)
- H6: PASS: mismatches+errors = 0; missing runs = 0
- H7: NOT RUN: NOT RUN

Decision (HOLDOUT.md rule): INTEGRATE_CANDIDATE
