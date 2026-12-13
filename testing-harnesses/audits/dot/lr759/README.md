# LR759: overlap the existing streaming scanner with SHA-256

Parallel boundary enumeration increased process CPU about 55–62%
on raw archives. Instead keep the exact incumbent cdcCut state
and run SHA-256 on an earlier immutable buffer while the producer
reads and scans the next buffer. A FIFO consumer writes results
in offset order, returning each buffer only when no hash reads
it. Only the unfinished chunk is copied between buffers as on
the stock reusable scanner. Test two 256 KiB slots, two 512 KiB
slots and three 512 KiB slots, stock A/A, plain and gzip, exact
offsets/chunk sizes/SHA-256, at most 1.5 MiB input backing per
scan. Audit-only, no production Store changes or claims about
cold I/O, concurrency across objects, or CPU quota below 2 cores.

All 100 real file arms and the edge race run preserved exact offsets,
sizes, and digests. Raw archive wall time with three 512 KiB slots:
CMake 91.94/92.02 -> 58.74 ms, curl 28.17/28.96 -> 15.98 ms.
Process CPU was 92.32/92.89 -> 106.43 ms and 28.50/29.25 ->
30.52 ms, respectively, much lower than LR758's 148.96/45.04 ms.
CMake gzip fell 310.64 -> 251.02 ms with similar process CPU;
curl gzip was only ~7% faster with ~10% more CPU. Two 256 KiB
slots kept charged allocations essentially the same as stock and
still reduced raw wall time 22% for CMake and 34% for curl, but
the CMake CPU increase was ~29%. This qualifies a narrow design
direction, not a default. Test CPU caps and several simultaneous
scans before adding even an opt-in native path.
