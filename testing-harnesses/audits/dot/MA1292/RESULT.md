# MA1292: late snapshot sidecar removes nearly all forced-cache-loss reread

End-to-end ext4 MA1257 capture on both sides, with either the late
file sidecar or MA1281's fused snapshot sidecar. Four interleaved pairs
per cohort, separate authenticated loopback origin. All 24 had an exact
signed range afterward, identical wire/readback and upload capture.
The original held file still supplies the staged stub header and tail.

| Condition | MA1257 file sidecar | MA1281 snapshot sidecar |
|---|---:|---:|
| Starts fully resident | 0 B local storage reads | 0 B |
| Starts cold, naturally resident after capture | 15,745,024 B | 15,745,024 B |
| Explicitly re-evicted after capture | 31,490,048 B | 15,777,792 B |

Every repeat agreed. In the artificial loss lane, prep accounted for
15,745,024 B in both arms; publish reread 15,745,024 B versus 32,768 B.
No bytes were accounted to send or verify on the caller process.
All 3,844 pages were initially cold in cold/evicted arms and were
confirmed cold again in the eviction lane at the precise phase cut.

Therefore the combined snapshot path can avoid the shifted read that
[MA1287](../MA1287/RESULT.md) exposed. Ordinary natural-cache lanes
did not change their local storage byte count. This is a controlled
upper-bound scenario using Linux process storage accounting, not a
device measurement, deployment prediction, or pack footprint saving.
