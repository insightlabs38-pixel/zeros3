# MA1277: overlap local sidecar construction with PUT and readback

Same qualified MA1226 builder and MA1257 one-pass capture in every arm.
File late, snapshot late, snapshot concurrently with existing signed
PUT and independent remote readback. Every operation waited for both
proofs before publishing the stub. The held file still supplies the
original index identity and stub header/tail. Six interleaved triples
per lane; all 54 offloads had a read index and exact signed range output.

| Lane | Complete median ms: file / snapshot / overlap | Final publication-phase median ms |
|---|---:|---:|
| 0.93 MiB | 8.56 / 8.36 / 6.21 | 2.38 / 2.40 / 0.47 |
| 15.0 MiB | 106.80 / 95.43 / 65.63 | 35.57 / 30.84 / 1.66 |
| 15.0 MiB, +3 ms per origin request | 125.95 / 111.46 / 76.73 | 38.70 / 35.59 / 4.94 |

Overlap beat same-view late in each of 18 paired comparisons. The
15 MiB builder took 29–33 ms; its wait after remote proof was about
1 microsecond when overlapped. File-builder logical bytes were
31,484,736 for a 15,744,224-byte pack, zero for both snapshot arms.
Each arm captured the same bytes and had one PUT, exact full readback,
and the existing stub proof; this does not infer physical disk bytes.
The last timing phase is not pure fsync: it also includes local checks
and any remaining builder work.

Two Go workers, Linux amd64, separate loopback origin, synthetic
incompressible seeded uploads; not a schedulability or tail guarantee.
No engine change. Hold any recommendation until a one-worker control
and real signed foreground latency tests. MA1279 digest fusion was
not in these measurements.
