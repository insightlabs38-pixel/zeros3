# MA4640: paced signed parity coalescing with equal worker budgets

Extend the exact MA4606 native proofs with measured loopback shaping.
Both arms use eight concurrent helper fetches at most; add fixed request
delay and one shared aggregate transfer gate. Separate a 1 ms and 12 ms
delay and 8 and 128 MiB/s nominal gate. Compare separate reads, touching
only, and an explicitly aggressive one-window variant. Preserve every
proof, physical byte count and roster. A loopback pacing cross-over is
not a WAN claim or a production policy.
