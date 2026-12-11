# MA1594: fragmented objects at the stock pipelined run size

DF73/74. Warm-pack the public Git and FFmpeg archives, extract
their actual logical chunk extents, then PUT two ordinary objects
that interleave those extents in forward/reverse order without
repacking the target. This exercises reuse of existing short runs
at stock 1 MiB cap, rather than forcing an artificially small cap.
Five interleaved pairs, 40 exact signed whole/interior reads; status,
byte count and streamed SHA match.

Per four requests the variant recycled 560 tasks. Median allocation
count fell 13,649 -> 11,989 (−12.2%) and median allocated bytes
1,150,960 -> 1,039,968 (−9.6%). Paired CPU ratios
.969 / .956 / .946 / .869 / 1.038. One modest slowdown; treat CPU
as secondary. Prior MA1592 contiguous runs showed little gain.
Qualify reuse without changing task budget or underlying packed
read size. This is a fragmented/dedup-layer workload, not a claim
that every concurrent stream gets the same savings.
