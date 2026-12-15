# MA3528: fewer durable automatic-expiry barriers
Both v1 and J2 normal/race validated precise bucket/prefix,
UTC threshold, 128-cap exhaustion, live state and restart.
With 147 eligible uploads, the first run retired 128, second
19; fresh/boundary and outside-prefix/bucket uploads survived.
No new frame encoding or durable field.

Width 1/8/16/32 issued 128/16/8/4 sync barriers in each format.
The injected 100 us delay stresses the effect, not a native
latency claim (ordinary width 1 was 141–143 ms; width 16
8.1–9.1 ms). Count barriers as the portable result.

Pre-cancel did not mutate. A failed second width-16 sync kept
the first 16 confirmed aborts and none of the failed group
visible, matching restart and exact retry. General power-loss
and part-write effects are not inferred. MA3530 tests signed
foreground interactions and the explicit cancellation boundary
before choosing any width. Existing interactive MPU abort is
unmodified; this is an automatic expiry experiment only.
