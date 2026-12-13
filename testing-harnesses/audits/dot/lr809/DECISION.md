# LR809: actual graded staging windows

Use LR808's exact frozen fixture and signal the two-worker control
only for low measured arrival rate and fewer than two in-flight
requests. Use an 18 MiB output target to activate 128+ record stage
batches. Apply the requested fan-out to the real preparation function;
keep the synchronous single-worker path and exact write order. Count
one, two, and four-worker windows at the stage itself, not the later
readback. Match foreground arrival IDs before comparing tail latency.

Require candidate two-worker coverage in at least four of six light
runs; without it, no policy performance conclusion. Then apply LR808's
timing gates: at least five light pairs >=8% faster in wall time, and no
burst p95 >5% slower in five pairs. Exact output identity and reopened
bytes in all cases. Preserve the diagnostic only unless both coverage
and performance pass. No changes to foreground request admission.
