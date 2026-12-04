# MA23: exact replication planning and bulk relay

Qualified DF32, lines 44110–46151. [Review](REVIEW.tsv), [method](METHOD.md), [reproduce](REPRODUCE.md). Seven retained changes and four tested alternatives; no engine, format or default changed on any published branch.

- Local plans stopped building a duplicate uniqueness map. In the 16,384-occurrence duplicate-heavy fixture, 1.81 → 0.93 MB/op with the same first offsets and every occurrence retained. The remote-only plan avoids local offsets; sparse signed v1 staging used 1.76 → 1.62 MB/op at 4,096 possible rows with 64 actual uploads.
- A 4,096-row bulk descriptor batch used 811 → 287 KB/op and 12,289 → 4,097 allocations without changing a wire byte. For bulk fetch, the already-encoded request supplies the full expected digest, never a shorter proof.
- Bounded scratch saved about 269 KB/op on the 8 × 2 KiB signed fetch. It retains at most four 256 KiB buffers; bytes are borrowed only for the duration of the existing callback. The no-wait budget path went from 168 to 24 B/op with exact limits and cancellation.
- The smaller frame pool was not selected. It kept 1.05 instead of 35.19 MB idle in the fixed 36-relay test, but median GC cycles rose from 3 to 61 and median latency rose from 1.26 to 2.26–2.46 ms. With GC off only for diagnosis, the medians converged at 1.25–1.28 ms. The client and local servers shared one process/heap in that test, not an independent WAN deployment. Fine classes also churned under mixed traffic.
- The selected stack kept the original frame pool. In a clean fixed replay it allocated 106.8 → 68.8 MB over 36 signed 64-row relays, with 3 → 1 median GC cycles. The selected stack’s timing varied by run; there is no general latency claim.

33 baseline and 33 selected focused checks passed, including signed relay, exact transfer and the transport ownership test. 30 race-enabled checks, standalone build, and 14 MA17–MA23 cumulative checks passed.
