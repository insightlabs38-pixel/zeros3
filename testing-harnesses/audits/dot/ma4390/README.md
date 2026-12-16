# MA4390: one-shot SQLite root roster
Clean standalone patch on frozen DF117/118. One producer stamp, exact inverse,
ordinary and race, Linux amd64/arm64. The real 44.9 MB SQLite fixture's four
signed 64-byte reads and one signed 64 KiB control exactly match SQLite bytes.
For 12 new local contexts at each early/middle offset, TotalAlloc was 415,776
vs 210,432 bytes; near the tail 346,656 vs 141,312. The counters describe Go
allocations in the direct-read arms, not bytes fetched, signed-request latency,
or retained heap. The instrumented MA4384 separately verified routing. Preserve
incumbent decode for wide, nested, and repeated-window reads. This is not
stacked on MA4380.
