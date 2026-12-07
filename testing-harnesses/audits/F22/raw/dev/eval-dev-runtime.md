# dev-runtime: frozen holdout evaluation

| arm | lane | bytes/PUT (median) | reps | flushes/PUT | p50 ms | acked |
|---|---|---|---|---|---|---|
| A | c1 | 31760 | 31890, 31760, 31757 | 2.0150 | 0.955 | [1203, 1203, 1203] |
| B | c1 | 27994 | 27994, 28090, 27984 | 2.0150 | 0.759 | [1203, 1203, 1203] |
| C | c1 | 31764 | 31757, 31767, 31764 | 2.0150 | 0.822 | [1203, 1203, 1203] |
| A | c16 | 17150 | 17079, 17150, 17211 | 0.5328 | 2.329 | [1203, 1203, 1203] |
| B | c16 | 16939 | 16912, 17017, 16939 | 0.5262 | 2.101 | [1203, 1203, 1203] |
| C | c16 | 17051 | 17051, 17290, 16919 | 0.5195 | 2.345 | [1203, 1203, 1203] |

L3 -rec (A/L1 segment bytes per PUT, median): 12441

- H1: PASS: B/A L1 bytes/PUT = 27994/31760 = 0.8814 (<= 0.90)
- H2: PASS: C/A L1 bytes/PUT = 31764/31760 = 1.0001 (within +-3%)
- H3: PASS: B/A L2 bytes/PUT = 16939/17150 = 0.9877 (<= 1.03)
- H4: PASS: B/A L1 flushes/PUT = 2.0150/2.0150 = 1.0000 (within +-5%)
- H5: PASS: B/A L1 p50 = 0.759/0.955 ms = 0.7947 (<= 1.05)
- H6: PASS: mismatches+errors = 0; missing runs = 0
- H7: NOT RUN: NOT RUN

Decision (HOLDOUT.md rule): INTEGRATE_CANDIDATE
