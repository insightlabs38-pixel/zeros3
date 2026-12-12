# LR612: Test maintenance scheduling at the actual process boundary

[HATS (FAST ’26)](https://www.usenix.org/system/files/fast26-ren.pdf)
separates maintenance interference by timescale and jointly schedules
background and foreground work. Its distributed LSM controller is not
a drop-in scheduler for local ZeroS3. The separation suggests measuring
work and arrival-to-response latency independently.
[SBB (OSDI ’26)](https://www.usenix.org/conference/osdi26/presentation/hu-kang)
and [Rakaia (OSDI ’26)](https://www.usenix.org/conference/osdi26/presentation/yang-rui)
distinguish actual request preemption and arrival from work selection.
[DGC (OSDI ’26)](https://www.usenix.org/conference/osdi26/presentation/lyu)
shows that managed-runtime maintenance can affect tails, but its JVM
architecture and the direction of its findings should not be transferred
to Go without measurement. [Go's scheduler source](https://go.dev/src/runtime/proc.go?h=func+sysmon)
shows a 10 ms long-running scheduling threshold, not a promised bound.

MA1879 measured scheduled-arrival lag to avoid losing ticker arrivals.
MA1883 varied GC and runtime parallelism. MA1885 tried a coarse explicit
yield and retained each scheduled request. MA1888 kept the same two OS
CPUs and moved Verify into a separate warm process; apps shared the same
store files, not the Go scheduler. Four rotated pairs per layout and
yield condition; 7,168 exact signed requests and 96 reports matched.
No network or production p95 claimed.

| Layout | Scheduled p95, one runtime no yield | Same with 512 KiB yield | Two runtimes no yield | Same with yield |
|---|---:|---:|---:|---:|
| Raw | 16.33 ms | 8.15 ms | 2.77 ms | 3.50 ms |
| DEFLATE | 21.22 ms | 7.01 ms | 8.44 ms | 3.72 ms |

Separate processes without yielding improved scheduled p95 on both test
layouts. An extra yield then had opposite signs by layout. Keep the
regular CLI separate, do not add automatic yields, and preserve the
probe for embedded callers that share a runtime. A production controller
would also need real network arrivals, CPU/cgroup and storage controls,
and tests under competing maintenance.
