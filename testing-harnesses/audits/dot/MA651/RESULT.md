# MA651: skip proved-chunk scheduling, but not a material lead

**NEGATIVE_WITH_EVIDENCE on measured native path.** Filtered replay kept identical verified pack count, pending chunk count, GET bytes, and exact user payloads across 144 native checks (4 each, 6 workloads, 3 arms, 2 pins). 8/24/64 real signed remote proofs with and without four new hot local objects. Same 8/24/64 GETs, 8.69/25.56/66.78 MB each. Actual all-remote queue shrank from 135/408/1,022 entries to zero; mixed queue shrank from 206/479/1,093 to 71.

Despite that work reduction, the original schedule was only 0.024–0.261 ms and at most 0.144% of the instrumented chunk-check wall median, already excluding the rest of full Verify. Candidate ranges overlap A/A in whole checks. No usable end-to-end performance claim; do not apply it as a throughput fix. Preserve code and the exact pending schedule test as a reference if a future large-live-set RSS profile actually attributes a meaningful footprint to these arrays.

Attribution includes the diagnostic bool count in each timed schedule except candidate's early exit, so it is not an isolated production-sort microbenchmark. Normal independent remote proof and current-body recheck remain unchanged. [MA653](../MA653/PLAN.md) moves to sizing buffers within the native pack proof instead.
