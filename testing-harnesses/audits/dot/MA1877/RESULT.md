# MA1877: Fixed Verify start rate separates service time from trace length

Stock DF79 vs MA1863. Six rotated fresh-process pairs per layout.
Both variants schedule three Verify starts at 0, 150 and 300 ms
with the same two ticker-paced signed readers. All 5,376 reads and
every Verify report were exact.

| Layout | Verify work, stock→scratch | Median request p95 | Reader trace time |
|---|---:|---:|---:|
| Raw 64 KiB | 205→141 ms | 682→412 µs | 358→433 ms |
| DEFLATE 64 KiB | 352→253 ms | 1419→735 µs | 378→527 ms |

The variants start the same number of checks, but a ticker can coalesce
late arrivals. The p95 measurement excludes waiting for the application
to start a request, while the trace duration captures those effects too.
Lower service time did not imply a shorter trace. This control is not
a network or production foreground-latency guarantee. The follow-up
records absolute scheduled arrival, start lag and completion for every
request so missed timer pulses cannot silently change the offered trace.

Reproduce from stock DF79 and MA1863 with the adjacent test and launcher.
