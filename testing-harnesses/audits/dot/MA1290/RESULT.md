# MA1290: early serial proof trades time to first PUT for shorter lifetime

Same MA1286 alternatives without injecting GC between PUT and readback.
Six interleaved pairs per lane, 36 exact signed offloads plus ranges;
source and wire byte counts, PUTs, GETs and verified bodies matched.

| Lane | Total median, late → early | Prep before PUT | Final publication phase |
|---|---:|---:|---:|
| 0.93 MiB | 8.25 → 8.32 ms | 1.36 → 2.53 ms | 1.69 → 0.51 ms |
| 15 MiB | 90.65 → 93.03 ms | 17.16 → 33.97 ms | 20.75 → 1.78 ms |
| 15 MiB, +3 ms/request | 109.91 → 100.02 ms | 19.73 → 34.59 ms | 24.62 → 5.01 ms |

Early had 3/6, 3/6 and 5/6 faster complete pairs. Wide undelayed
outliers occurred in both directions; allocations were essentially
identical. The reproducible effect is moving local proof before PUT,
not a general completion-time reduction. Prefer late when time to
first request matters. Early is a candidate when prolonged readback
makes the 15 MiB lifetime cost undesirable, and needs no concurrent
builder. No default change and no provider claims.
