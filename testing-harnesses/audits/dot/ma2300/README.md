# MA2300: bounded COVER workspace pays in whole offline repack
Use the fixed, ephemeral packed hash table from MA2294 only for small native context training inputs at most 128 KiB. The larger native dictionary path remains unchanged. Same test matrix as MA2292: 54 actual repacks, source archive windows plus DF83 JSON, exact full output pack hashes, codec counts, bytes and 3,276 reopen reads.

| Store | Allocated bytes vs two stocks | Process CPU | Wall |
|---|---:|---:|---:|
| 1,280 JSON objects | .897 / .897 | .853 / .936 | .852 / .932 |
| JSON + nginx release windows | .925 / .925 | 1.016 / .970 | 1.018 / .978 |
| JSON + curl release windows | .924 / .922 | 1.009 / .955 | 1.000 / .957 |

Every paired repack allocated less. Impact is 10% for small-only and 7–8% on mixed inputs; differential CPU was inconclusive in the mixed workloads. Allocation traffic is not retained or RSS; MA2294 showed no measurable live-heap increase after collection. This is the fixed table, not the separately tested adaptive grower or reuse scratch owner. Run bash ma2300/run.sh from the audit harness root.
