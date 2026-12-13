# MA2526: distinguish bytes saved from wall time in namespace replication

DF86 issues source and destination describes concurrently. Saving the
destination roster does not necessarily shorten the operation if the
full source response is still the critical path. Run two exact binaries,
stock and MA2522, on signed 24-object identical replication cohorts from
two real archives. Measure local loopback, per-peer independent 5 MiB/s
response delays, a shared 5 MiB/s response delay, and a destination-only
5 MiB/s bottleneck. A/A/B order is implemented with separate process runs
in A0/B/A1 order. These are injected body service times, not real WAN
predictions. Keep exact conditions, restored content and no-payload/no-new-
history invariants. Distinguish source and destination response body counts.

Result: all 72 runs were exact no-op replications. Curl destination bytes
fell from 188,111 to 10,199; CMake from 423,095 to 10,223. Source bytes
did not change. At the shared simulated rate, curl went from 77–79 to
43 ms and CMake from 173–174 to 96 ms. The independent-link lanes saw
little change: the full source response still paced the operation.
Destination-only bottlenecks showed large gains, as expected. Prefer
the shared or asymmetric case when estimating completion-time benefit;
even where time is unchanged, destination traffic is still lower.
