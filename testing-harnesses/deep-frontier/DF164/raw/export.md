Bundle export of a snapshot of each hold-out store (1564 chunks, 113.6 MB), caches empty, two rounds, means. Engine: final candidate.

| link | store | arm | wall s | CPU s | GETs | MB | peak RSS MB |
|---|---|---|---|---|---|---|---|
| 20/1000 | hold-cdc | base | 4.99 | 0.97 | 1004 | 38.0 | 138 |
| 20/1000 | hold-cdc | new | 0.98 | 0.64 | 262 | 38.4 | 138 |
| 20/1000 | hold-auth | base | 3.19 | 1.32 | 588 | 28.1 | 194 |
| 20/1000 | hold-auth | new | 1.13 | 1.32 | 142 | 28.3 | 206 |
| 20/1000 | hold-strong | base | 4.66 | 9.62 | 497 | 18.1 | 222 |
| 20/1000 | hold-strong | new | 3.35 | 9.74 | 212 | 18.1 | 226 |
| 80/100 | hold-cdc | base | 20.11 | 1.41 | 1008 | 38.0 | 136 |
| 80/100 | hold-cdc | new | 4.89 | 0.85 | 276 | 38.6 | 140 |
| 80/100 | hold-auth | base | 12.51 | 1.51 | 589 | 28.1 | 192 |
| 80/100 | hold-auth | new | 5.05 | 1.56 | 166 | 29.2 | 201 |
| 80/100 | hold-strong | base | 11.95 | 9.35 | 501 | 18.1 | 221 |
| 80/100 | hold-strong | new | 6.34 | 9.20 | 218 | 18.1 | 217 |

Bundle digests per store, all arms and links: {'hold-cdc': ['f007672c9055'], 'hold-auth': ['d5ee5aa5aab1'], 'hold-strong': ['95fac14312d9']}
