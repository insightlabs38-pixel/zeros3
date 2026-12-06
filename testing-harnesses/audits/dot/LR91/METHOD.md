# LR91 first screen

Freeze the MA151-selected source; test a generated private clone with a
bounded, per-command buffer. The zero control calls original recall, 32 KiB
is the controlled same size, and 128/256/512/1024 KiB test wider direct
requests. No page cache, concurrency, stage rewrites or file proof changes.
The buffer grows only to the smaller of its limit and the largest physical
pack encountered. Keep actual fsync and complete local-file verification.

Three rotated process cohorts, many/few packed lanes with the same 24
blocked records each and 0/9 ms artificial per-GET delay. Read actual HTTP
request counts and exact output from real loopback store/pack operations.
Timing is local shaped latency; request bytes are payload, not protocol or
retry overhead. The memory statistic includes the proxy/server in-process;
interpret only the explicit copy cap as client-buffer geometry.
Cover failed staged verification and one retry cut at multiple quantums.
Proceed to staging concurrency only if a strong serial baseline leaves
measurable room and preserving publish order/cleanup is worthwhile.
