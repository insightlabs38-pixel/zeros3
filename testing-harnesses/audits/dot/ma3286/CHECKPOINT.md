# MA3286: Repeated spread and sequential controls

Five counterbalanced exact signed runs per shape/delay/arm,
60 receipts each normal and race. In all ten normal spread
pairs, origin body bytes were 592→128 KiB, and the candidate
within-burst median beat both stock arms. Race shows the same
direction despite natural origin request-order differences.
Serial body bytes stayed at 96 KiB across all lanes.

With the 8 ms origin delay, serial maxima by arm had medians
9.74/9.85/9.56 ms normal and 12.41/11.91/12.69 ms race.
The prior isolated 48 ms normal candidate maximum did not
reappear as a repeatable pattern. These are loopback trace
results, not an S3 tail-latency estimate.

The original 60-receipt cohorts are recorded separately from
the subsequently added unique-range, no-repeat control,
which remains pending. The clean standalone patch gate requires
that control as well as normal/race and both Linux builds.
