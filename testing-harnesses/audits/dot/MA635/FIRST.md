# MA635: preliminary warm-read receipts

All three build arms verified exact native/signed body bytes on both affinities. The base and alias are the same binary; candidate is isolated over exact MA632. Five equal-sized samples per block, opposite arm order on CPU0 and CPU8; raw arrays retained. Allocations use Go runtime cumulative counters, and the measured signed handler includes routing, verification, streaming, and recorder/correctness checks, not client signing and socket transport. Each arm also verified actual signed localhost 206 correctness. No production workload percentage estimated.

| Scope | Base / alias [CPU0, CPU8] median ns | Candidate [CPU0, CPU8] | Mean alloc/request base → candidate |
|---|---:|---:|---:|
| exact 192 B native final range, warmed verified cache | [470 / 436, 472 / 448] | [323, 347] | 400 → 240 B; 4 → 1 |
| signed HTTP handler, reused immutable request | [9571 / 9361, 9389 / 9850] | [9243, 10101] | 5056 → 4848 B; 86 → 81 |

The signed handler removed 208 allocated bytes (4.1%) and five allocations (5.8%) per checked read in both repeats; signed timing is mixed and not a claimed speedup. Native-only timing is 22–31% lower than either alias, scoped to warmed one-record short reads. The candidate awaits stricter affected qualifications and no-cache/multi-chunk controls. No change selected in this checkpoint.
