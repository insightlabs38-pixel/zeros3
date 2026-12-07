# holdout: frozen holdout evaluation

| arm | lane | bytes/PUT (median) | reps | flushes/PUT | p50 ms | acked |
|---|---|---|---|---|---|---|
| A | c1 | 28363 | 28370, 28363, 28354 | 2.0106 | 0.846 | [1698, 1698, 1698] |
| B | c1 | 24706 | 24921, 24706, 24619 | 2.0106 | 0.975 | [1698, 1698, 1698] |
| C | c1 | 28351 | 28351, 28373, 28351 | 2.0106 | 0.986 | [1698, 1698, 1698] |
| A | c16 | 14297 | 13728, 14377, 14297 | 0.5200 | 2.678 | [1698, 1698, 1698] |
| B | c16 | 13489 | 13506, 13451, 13489 | 0.5224 | 2.542 | [1698, 1698, 1698] |
| C | c16 | 14259 | 14384, 14259, 14218 | 0.5188 | 2.819 | [1698, 1698, 1698] |

L3 -rec (A/L1 segment bytes per PUT, median): 9037

- H1: PASS: B/A L1 bytes/PUT = 24706/28363 = 0.8711 (<= 0.90)
- H2: PASS: C/A L1 bytes/PUT = 28351/28363 = 0.9996 (within +-3%)
- H3: PASS: B/A L2 bytes/PUT = 13489/14297 = 0.9435 (<= 1.03)
- H4: PASS: B/A L1 flushes/PUT = 2.0106/2.0106 = 1.0000 (within +-5%)
- H5: FAIL: B/A L1 p50 = 0.975/0.846 ms = 1.1530 (<= 1.05)
- H6: PASS: mismatches+errors = 0; missing runs = 0
- H7: PASS: control cur 25693 vs A L1 28363 = 0.9059 (within +-10%); order combined-prezero 13436 < prezero-srf 17648 < cur 25693

Decision (HOLDOUT.md rule): HOLD (rule outcome not covered by HOLDOUT.md decision rule; reported, not repaired)
