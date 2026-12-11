# MA1387: escaped-size selection with signed traffic and response reuse

Compare normal size estimation with the MA1382 combined sampling/tail gate. Both arms use MA1381's bounded idle response reuse and MA1375-style reads. Separate workload for each key shape, 1 and 4 clients, seven counterbalanced rounds. All 2,800 timed signed XML digests and lengths matched.

| Shape | Clients | Allocation baseline → gated | Paired p95 median baseline → gated | Gated p95 faster |
|---|---:|---:|---:|---:|
| Escaped | 1 | 3.20→1.29 MB | 4.15→3.23 ms | 6/7 |
| Escaped | 4 | 3.20→1.29 MB | 15.05→11.02 ms | 7/7 |
| Escaped long tail | 1 | 784→509 KB | 1.79→1.64 ms | 5/7 |
| Escaped long tail | 4 | 780→508 KB | 5.00→4.30 ms | 6/7 |
| Short ASCII | 1 / 4 | unchanged within 32 B | 0.93→1.11 / 2.42→2.39 ms | 2/7 / 3/7 |
| Long ASCII | 1 / 4 | unchanged within 1 KB | 1.71→1.70 / 7.61→8.33 ms | 5/7 / 2/7 |
| Skewed URL-safe | 1 / 4 | unchanged within 4 KB | 1.54→1.46 / 3.88→3.62 ms | 5/7 / 5/7 |

Useful shape-specific allocation gains repeated over signed traffic with pooling in place. Some unchanged-allocation controls had worse p95, so don't select a default from this pass. Next separate the cheap gate overhead from complete key encoding cost and qualify a leaner gate only if the ordinary URL paths hold.
