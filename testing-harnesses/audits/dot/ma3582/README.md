# MA3582: prefix scratch transfers to whole signed workloads
Fresh stores in balanced two-stock/one-candidate order.
Measured from signed part uploads through signed completion
and prefix quiescence; validates ETag and final signed
GET outside the measured interval. Client/loopback CPU and
allocations are included. Same exact prefix patch as MA3580.

| Two stock median allocations | Candidate | Workload |
|---:|---:|---|
| 23.87 / 22.44 MB | 13.48 MB | Raw immediately completed, one client |
| 31.73 / 30.90 MB | 19.04 MB | Compressed, prefix explicitly settled |
| 72.26 / 71.59 MB | 44.28 MB | Four overlapping raw uploads |

All four paired allocation rounds beat both stocks in each
shape. Ordinary checked 72 exact signed final reads across
all arms; race checked 18 more. Prefix readiness equivalent
in single lanes and varied in the four-client lane. Mixed
elapsed across equivalent repeats, not a throughput claim.
