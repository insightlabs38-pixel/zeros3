# LR860 · Let optimizer programs borrow idle serving cache, not displace it

The [FAST 2026 HARE paper](https://www.usenix.org/system/files/fast26-ye.pdf)
shows why misses should be counted with the resource budget fixed.
Its allocations are not a port target: ZeroS3 roles share a process
and identities. [LDC, EuroSys 2026, §3](https://shreesha00.github.io/assets/papers/ldc_eurosys26.pdf)
separates admission from a checked cache hit and documents the cost
of overdoing isolation. [Memshare](https://www.usenix.org/system/files/conference/atc17/atc17-cidon.pdf)
adds the useful idea of borrowing unused budget, not reserving it.

Extend LR857 with a bounded, reversible two-queue model. A background
hit can reuse a resident serving program without touching its recency.
Background insertions only evict background programs and use the same
total charged payload cap. Foreground hits take ownership; foreground
misses evict borrowed space first. No duplicate cache keys or reserved
idle slice. Separate admission histories are not counted as payload.
Three seeded 18,000-event traces per layout; decode counts, not latency.

At 16 MiB, disjoint foreground/background misses were 279/768 with
borrowing, equal to shared and better than 279/36,000 probe-only.
With fitting overlap, borrowing was 131/980 vs shared 108/943.
With shifted overlap, borrowing traded 149 additional foreground
decodes for 289 fewer background decodes against shared. In a
foreground-filling lane, borrowing matched probe-only foreground but
only modestly reduced its background work. At 2 MiB the disjoint
borrower could hardly retain anything.

Hold any production admission change. The model validates the
payload cap, not memory overhead, benchmark latency or concurrency.
The real MA3125 scope has to show avoidable program work first.
