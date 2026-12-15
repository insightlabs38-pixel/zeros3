# MA3518: no-index multipart scan fairness trial
Normal/race controlled pauses confirm a point read passes only
the detached scan. A direct late multipart create stays blocked
under commitMu in either arm and ultimately sees the bucket gone.
Fixed signed HEAD/DELETE cohorts read exact status and persisted
empty deletions. No per-bucket count or packet change.

At 65,536 synthetic foreign uploads: median HEAD p95 2.50 to 0.48
ms, DELETE p95 1.96 to 1.29 ms, and cohort 12.81 to 9.76 ms
(all 4/4 favorable). The 4,096 code path did not detach in either
arm, despite unequal measured timing: do not infer a small-roster
regression from that placebo comparison. MA3522 adds repeated stock
controls and a second synthetic bucket skew at 16,384 and 32,768.

Live membership writers take commitMu (create/abort/completion);
map replacement and shared-journal apply occur while opening.
Still require a clean guard and a reviewed lock invariant if adopted.
