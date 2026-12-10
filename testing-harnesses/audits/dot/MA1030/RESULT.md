# MA1030: selectively storing exact translated frames raw, holdout

Decision: preserve the experiment; do not select this policy as the general default. Independent chronological jq, nginx and curl release pairs; exact DF65/66 base 097a411.

| Held-out pair | Raw frames picked | Pack allocation | Local pack returned bytes p95, 4 KiB |
|---|---:|---:|---:|
| jq 1.6→1.7 | 5 | 1,650,688→1,667,072 (+0.99%) | 309,302→86,732 (−72.0%) |
| nginx 1.26.3→1.28 | 0 | 1,462,272→1,462,272 | 1,069,244→1,069,244 |
| curl 8.15→8.17 | 8 | 5,537,792→5,636,096 (+1.78%) | 2,289,091→2,219,202 (−3.05%) |

- Three rounds per shape with unchanged A/A and native ordinary controls. All 5,184 signed ranges and 36 whole responses matched. Native translated reads also asserted the authority range counter without fallback. Measured local pack ReadAt returned bytes, not device or network traffic; ordinary can take other I/O paths.
- Same observed jq 4 KiB bytes in every round; same directional loopback timing across three pairs. curl timing inconclusive and nginx unchanged despite small selection CPU. Candidate choice itself cost ~17–30 ms jq, 42–44 ms nginx, 250–260 ms curl in the test.
- The 2% closure budget is a useful bound on these cases but not a reliable performance signal. Check independently sampled request offsets at selection time and qualify only if cold dependency read cost predicts a benefit across families. No format or default change.
- Reproduce with MA1026 counters and MA1028 source generator, run script, fixture SHA pins and native matrix.
