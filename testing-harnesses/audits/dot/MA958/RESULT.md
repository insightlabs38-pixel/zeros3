# MA958: use the verified STORED window directly for one writer call

Both arms contain the MA949 back cap. Bypass only the second output allocation/copy for one STORED segment; the read-ahead operation, validation and bytes written are otherwise the same. Both release-derived fixture sets verified signed 206 responses and exact whole native replay. The verified body cache was purged between timed requests, without flushing OS pages. All 640 timed signed ranges passed.

| Target | Lane | Paired wall ratio | Allocated bytes ratio | Allocation count ratio | Exact logical and pack counters |
|---|---|---:|---:|---:|---:|
| 65536 | deflate | 1.160 | 1.003 | 1.003 | 5/5 |
| 65536 | header-to-stored | 0.992 | 0.998 | 0.993 | 5/5 |
| 65536 | raw-directory | 1.394 | 1.000 | 1.004 | 5/5 |
| 65536 | stored-512k | 0.972 | 0.922 | 0.986 | 5/5 |
| 65536 | stored-64k | 0.981 | 0.933 | 1.001 | 5/5 |
| 65536 | stored-early | 0.932 | 0.975 | 0.988 | 5/5 |
| 65536 | stored-middle | 0.982 | 1.007 | 0.995 | 5/5 |
| 65536 | tiny-stored | 0.771 | 0.950 | 0.993 | 5/5 |
| 8388608 | deflate | 1.046 | 1.016 | 1.004 | 5/5 |
| 8388608 | header-to-stored | 0.934 | 1.000 | 1.000 | 5/5 |
| 8388608 | raw-directory | 0.863 | 1.000 | 1.000 | 5/5 |
| 8388608 | stored-512k | 0.733 | 0.842 | 0.993 | 5/5 |
| 8388608 | stored-64k | 0.980 | 0.910 | 0.994 | 5/5 |
| 8388608 | stored-early | 0.827 | 0.988 | 0.994 | 5/5 |
| 8388608 | stored-middle | 0.939 | 0.990 | 0.994 | 5/5 |
| 8388608 | tiny-stored | 0.830 | 1.000 | 0.993 | 5/5 |

Logical canonical requests and actual pack calls/bytes matched in 80/80 pairs. On the wide 512 KiB lane the change saved 15.8% allocated bytes (timed wall ratio 0.733), while the 4 KiB lanes saved little. Keep this as an optional memory candidate for larger partial reads. It is not a general latency recommendation; the raw and DEFLATE controls were noisy. Independent writer/short-read qualification would precede any integration.
