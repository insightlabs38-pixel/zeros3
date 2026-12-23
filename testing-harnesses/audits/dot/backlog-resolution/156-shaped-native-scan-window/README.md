# 156: Native shaped-link scan-window economics

F23-I003/DF22. Exact owner DF139 8c8941471b643db3f833a6246fb3f0795041c396 and engine 93e4d6b121baf1c85a95bea369802a5ec3e09c7c. Actual native Store and loopback S3 endpoint under the test's sole control. Two native offloaded ~16 MiB raw packs containing 512 distinct real CLDR/ELF 64 KiB records. Local proxy imposes shared 100 or 1000 Mbit/s token rate and 80 ms latency; actual quoted RTT and measured transfer rate included in receipts. No external network or provider claims. One or two scans at a time, three rotating repeats, only native scan window varied (4, 8 or 16 MiB); individual range limit, depth and memory/admission guards unchanged. Each scan hashes the complete pack against the original local pack's SHA, all native remote byte/request counters and final scratch release check exact.

| Shaped rate / scans | 4MiB median ms | 8MiB | 16MiB | 4/8/16 MiB peak held windows |
|---|---:|---:|---:|---|
| 100 Mbit / 1 | 1535 | 1517 | 1805 | 8/16/32 MiB |
| 100 Mbit / 2 | 2821 | 2834 | 2938 | 16/32/64 MiB |
| 1000 Mbit / 1 | 353 | 306 | 376 | 12/16/32 MiB |
| 1000 Mbit / 2 | 406 | 372 | 473 | 24/32/64 MiB |

All lanes have identical bytes: 16,781,312 per scan, requests 5 vs 3 vs 3. 16 MiB windows still issue <=8 MiB ranges, doubling peak held windows with no request reduction relative to 8 MiB and a 23–27% median wall regression in the shaped 1 Gbit lanes. At 100 Mbit two scans 4 MiB yields similar wall with half the held windows, but four extra GETs across two scans. The high-rate shared transfer estimates and actual RTT show variability; retained full receipts include host-noise outliers. A coarse BDP rule alone does not determine actual request scheduling and reserved memory tradeoffs.

Held as a default; current 8 MiB remains appropriate for these measured lanes. Future lower-rate memory-constrained adaptive choice needs request pricing, cold-read mix and real link validation; extending individual range semantics is separate, not justified here.

Reproduce on Go 1.27 and exact pinned source, set ZEROS3_LZRC131_ROOT to corpus parent and GOMAXPROCS=2, run TestBacklogScan156 with the two code files. All 36 controlled scans passed with exact pack bytes; no cumulative integration.
