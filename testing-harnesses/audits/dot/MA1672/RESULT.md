# MA1672 | Parallel LIST moves pressure onto peers

Follow-up to MA1669: one extra worker across the process, now with 1/2/8 simultaneous signed listing clients and a mixed 2-LIST/6-GET cohort. Same request and response content in each arm. All 3,192 signed XML/object responses match expected bytes.

| Cohort | LIST median trial p95, serial → parallel | GET median trial p95 |
|---|---:|---:|
| One listing client | 1.77 → 1.58 ms | n/a |
| Two listing clients | 2.66 → 2.80 ms | n/a |
| Eight listing clients | 23.19 → 24.44 ms | n/a |
| Mixed peers | 3.23 → 3.11 ms | 0.151 → 0.181 ms |

Eight LIST clients also increased median wall for the cohort from 98.1 to 109.2 ms and CPU from 190.4 to 211.9 ms. The single-client benefit isn't enough to spend peer latency and throughput. Keep the serial path, not a tuned parallel default.
