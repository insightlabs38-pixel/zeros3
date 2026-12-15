# LR972: the three-version size optimum is not the expiry optimum

All edge costs come from exact LR970 codec replay at 16 KiB, all six
ordered reference directions per role. The enumerator prices one explicit
64-byte directional recipe overhead per dependent tensor slice. File
layout, device allocation and request latency are **not** modeled.

| Three visible versions, all three roles | Independent | Size-only best | One reference hop allowed |
|---|---:|---:|---:|
| OLMo | 2,129,989 B | 1,794,024 B | 1,794,309 B |
| Pythia | 1,257,765 B | 1,110,508 B | 1,110,537 B |
| SmolLM2 | 1,835,574 B | 1,762,918 B | 1,767,155 B |

Keeping the size-only layout after dropping the oldest raised OLMo to
1.60 MB and Pythia to 0.99 MB, vs 1.42 MB and 0.84 MB if the surviving
pairs were stored independently. Repricing after expiry selected 1.20 MB
and 0.76 MB. If only the head survives, the unchanged planner kept 2.02×
and 2.37× the independently encoded OLMo and Pythia head sizes. Smol prior
chains released with the head-only holdout intact; dropping the middle
instead kept hidden dependencies and was worse than independent encoding.

Limiting references to one hop costs only 285 B, 29 B and 4,237 B on the
respective full histories. It bounds the modeled worst read to 1.97×,
1.86× and 1.97× (vs 2.79×, 2.70× and 2.91× unrestricted). A 1.20×
cold-charge constraint selects no delta for any role or retention set.
These are per-tensor aggregate frame cost ratios, not measured p95, no
latency or physical-reclaim claim. Prefer pricing retained dependencies
and a one-hop control before any native change. Maintain independent
fallback, and leave the default alone.
