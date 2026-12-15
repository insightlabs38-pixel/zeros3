# MA3828: wide executable replay with request-local scratch

Standalone DF108/109 change. Wide reads reuse a private buffer, not
a shared pool or retained cache. Requests below 1 MiB do not opt in.
Original window geometry, hashes, clipped bytes and checked read
failure are unchanged. Both authentic native compiler and PE controls
passed ordinary/race; range boundaries and producer were retested.

Wide allocation reproduced MA3800: compiler whole 28.36 to 4.28 MB,
late wide 4.26 to 1.06 MB; PE whole 1.82 to 0.69 MB. Sparse compiler
and PE allocations were exact ties and median elapsed ratios about
1.01 and 1.00. Wide elapsed was mostly mixed, not a throughput claim.
Both Linux builds and exact patch/inverse are part of the gate.
