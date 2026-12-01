| store | point | clients | base ops/s | cand ops/s | ops ratio | CPU/req ratio | p99 ratio |
|---|---|---:|---:|---:|---:|---:|---:|
| cdcz | mixed | 2 | 875 | 1491 | 1.70 | 0.59 | 0.56 |
| cdcz | mixed | 8 | 852 | 1381 | 1.62 | 0.62 | 0.59 |
| cdcz | mixed | 32 | 823 | 1307 | 1.59 | 0.63 | 0.54 |
| cdcz | mixed-cold | 8 | 731 | 1253 | 1.71 | 0.58 | 0.55 |
| cdcz | mixed-hot | 8 | 10574 | 10689 | 1.01 | 0.99 | 1.00 |
| cdcz | mixed-puts | 8 | 626 | 996 | 1.59 | 0.63 | 0.57 |
| cdcz | mixed-zipf | 8 | 1221 | 2094 | 1.72 | 0.58 | 0.55 |
| cdcz | r4k | 4 | 7182 | 10165 | 1.42 | 0.69 | 0.63 |
| cdcz | r4k | 64 | 7095 | 10140 | 1.43 | 0.70 | 0.70 |
| cdcz | r64k | 16 | 4868 | 6829 | 1.40 | 0.71 | 0.69 |
| cdcz | seq | 4 | 893 | 1319 | 1.48 | 0.67 | 0.64 |
| cdcz | small | 16 | 18337 | 19275 | 1.05 | 0.95 | 0.79 |
| cdcz | whole | 1 | 51 | 81 | 1.59 | 0.65 | 0.56 |
| cdcz | whole | 16 | 83 | 143 | 1.73 | 0.58 | 0.53 |
| delta | mixed | 2 | 1448 | 1770 | 1.22 | 0.82 | 0.80 |
| delta | mixed | 8 | 1417 | 1655 | 1.17 | 0.85 | 0.82 |
| delta | mixed | 32 | 1410 | 1627 | 1.15 | 0.87 | 0.88 |
| delta | mixed-cold | 8 | 1341 | 1534 | 1.14 | 0.88 | 0.88 |
| delta | mixed-hot | 8 | 9524 | 9439 | 0.99 | 1.00 | 1.04 |
| delta | mixed-puts | 8 | 1022 | 1169 | 1.14 | 0.88 | 0.90 |
| delta | mixed-zipf | 8 | 2004 | 2274 | 1.13 | 0.88 | 0.87 |
| delta | r4k | 4 | 8496 | 9923 | 1.17 | 0.85 | 0.79 |
| delta | r4k | 64 | 8296 | 9552 | 1.15 | 0.87 | 0.89 |
| delta | r64k | 16 | 5858 | 6583 | 1.12 | 0.89 | 0.90 |
| delta | seq | 4 | 1266 | 1453 | 1.15 | 0.87 | 0.76 |
| delta | small | 16 | 12739 | 13141 | 1.03 | 0.96 | 0.93 |
| delta | whole | 1 | 85 | 96 | 1.12 | 0.90 | 0.81 |
| delta | whole | 16 | 168 | 204 | 1.21 | 0.83 | 0.82 |

cdcz   rule 1 exact (failed requests/runs): 0.00 PASS  (n=14)
cdcz   rule 2 median ops ratio >= 1.10: 1.59 PASS  (n=14)
cdcz   rule 3 min ops ratio >= 0.90: 1.01 PASS  (n=14)
cdcz   rule 4 median CPU/req ratio <= 0.90: 0.64 PASS  (n=14)
cdcz   rule 5a median p99 ratio <= 1.00: 0.58 PASS  (n=14)
cdcz   rule 5b max p99 ratio <= 1.25: 1.00 PASS  (n=14)
delta  rule 1 exact (failed requests/runs): 0.00 PASS  (n=14)
delta  rule 2 median ops ratio >= 1.10: 1.15 PASS  (n=14)
delta  rule 3 min ops ratio >= 0.90: 0.99 PASS  (n=14)
delta  rule 4 median CPU/req ratio <= 0.90: 0.87 PASS  (n=14)
delta  rule 5a median p99 ratio <= 1.00: 0.87 PASS  (n=14)
delta  rule 5b max p99 ratio <= 1.25: 1.04 PASS  (n=14)
