# Combined tree against DF147 alone and the pin

3 interleaved rounds of 1.5 s, medians; client, corpus and cells of code/HOLDOUT.md (a check for lost gains, not a held-out run).
A first +5 ms row of the combined binary was discarded: it was built without the lab delay (build tag), so it ran at full speed.

| cell | arm | acks/s | p50 ms | p99 ms | CPU us/ack | written B/ack | failed, inexact |
|---|---|---|---|---|---|---|---|
| s1 | pin | 1144 | 0.79 | 2.35 | 740 | 5918 | 0, 0 |
| s1 | own | 1076 | 0.84 | 2.21 | 801 | 5859 | 0, 0 |
| s1 | comb | 1099 | 0.83 | 2.29 | 776 | 5857 | 0, 0 |
| s64 | pin | 8622 | 7.12 | 14.22 | 176 | 1714 | 0, 0 |
| s64 | own | 13148 | 4.42 | 11.66 | 138 | 1447 | 0, 0 |
| s64 | comb | 13173 | 4.42 | 10.39 | 137 | 1444 | 0, 0 |
| s256 | pin | 8309 | 29.10 | 65.73 | 179 | 1447 | 0, 0 |
| s256 | own | 17480 | 13.15 | 34.37 | 108 | 1100 | 0, 0 |
| s256 | comb | 17263 | 13.54 | 37.41 | 113 | 1093 | 0, 0 |
| s64+5ms | pin | 1221 | 52.77 | 62.11 | 281 | 1514 | 0, 0 |
| s64+5ms | own | 5117 | 10.66 | 23.22 | 161 | 1270 | 0, 0 |
| s64+5ms | comb | 5202 | 10.65 | 23.06 | 160 | 1272 | 0, 0 |
| put64 | pin | 16839 | 3.39 | 9.38 | 97 | 625 | 0, 0 |
| put64 | own | 16692 | 3.43 | 8.89 | 93 | 619 | 0, 0 |
| put64 | comb | 16383 | 3.50 | 9.94 | 96 | 625 | 0, 0 |
