# MA1879: Absolute departure times expose scheduler wait in concurrent Verify

Six fresh-process pairs per shape, same three Verify starts at 0, 150 and
300 ms; two clients replay every nominal request, no ticker coalescing.
All 5,376 signed reads and 72 Verify reports were exact. Candidate is
the standalone private raw+DEFLATE scratch patch (MA1863).

| Layout | Verify work | In-handler p95 | Schedule-to-response p95 | Release lag p95 |
|---|---:|---:|---:|---:|
| Raw 64 KiB | 201.4→129.4 ms | 609→401 µs | 3.32→12.08 ms | 3.04→11.33 ms |
| DEFLATE 64 KiB | 309.0→239.5 ms | 924→743 µs | 5.04→17.43 ms | 4.58→16.91 ms |

Medians of per-process measurements. Scheduled p95 includes application
wait before handler entry. The faster verifier reduced its working time
but did not improve foreground scheduled p95 on this two-P runtime.
This is an in-process scheduler control, not production network latency.
