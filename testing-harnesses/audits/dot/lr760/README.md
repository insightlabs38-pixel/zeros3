# LR760: exact scan pipeline under CPU and concurrency pressure

Use LR759's FIFO pipeline and same exact stock stream scanner.
Interleave two stock duplicates, two and three 512 KiB slot
pipelines, with one/two/four simultaneous processes' worth of
requests in a single process at GOMAXPROCS 1, 2 and 4. Each pair
scans genuine CMake and curl archive files. Measure cohort wall
time, process CPU, individual request duration and allocated
bytes; assert all chunk offsets, lengths and digests exactly.
This is warm file I/O, no HTTP or cold disk. Answer whether a
later native pilot should be limited to a single large scan
with idle cores, not enabled by default across a directory.

All 180 arms matched exact scan plans. At two cores with one
large archive, median wall was 87.26/88.10 ms stock vs
51.31/48.45 ms with two/three slots, for ~4–7% more CPU
and about 0.53/1.06 MB more allocations. At one core neither
pipeline helped, and the four-job/three-slot cohort was 11–15%
slower. At two cores with four jobs, wall was effectively
flat while CPU and allocations rose. At four cores with four
jobs the quickest median improved ~11% but spent ~13% more
CPU and much more memory. Keep stock for directory and busy
mixed loads; a single-large-file native pilot can measure
whether signed replication sees any material gain.
