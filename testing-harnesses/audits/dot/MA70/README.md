# MA70: decoded-window cache and bit-patch replay

DF39 a87a40f2, actual contiguous lines 99,476–100,148. Scope ends before
deflate translation. Implementation and tests are isolated under audit/dot.

| Result | Scope and decision |
|---|---|
| **Ghost ring** | Same 4,096-key FIFO per shard, across three exact wraps. One-shard first-touch churn fell from 175 to 2 allocated B/op; distributed from 201 to 37–47 B/op. Reserved FIFO slices for all shards fell 2,997,760→2,621,440 B. Map capacity is separate. **PATCH_READY.** |
| **Window checksum contention** | Keep CRC on every resident hit, move calculation out of the shard mutex. Four concurrent same-shard native range-decoder calls (in-process, not HTTP) improved from 890→492 ns/op executable and 900→510 ns/op stored ZIP in the first interleaved series. Second series 890→602 and 904→514. Independent shards show no reliable gain. The stricter CRC-before-touch alternative still saves contention but less. **PROMISING, no universal default claim.** |
| **Fused lookup** | Removes duplicate cache lookup only when no earlier direct output is pending. Native exact output and counters matched; hot gains were small and noisy and combined did not consistently beat the CRC-only variant. **NO_BENEFIT as an independent patch.** |
| **Bit-patch buffer reuse + shifted copies** | Request-local sparse member cache, crossing scratch, and frame scratch preserve exact proof and source I/O. 256-byte members: 128-byte reads 233,893→121,736 B allocated; whole 768 KiB 3,099,758→1,166,822; same 34,305 / 821,256 body B respectively. At 4 KiB members, whole allocation 1,706,984→879,972. Shifted 32 KiB frame medians 58.6→16.2 µs in isolation at the same output allocation. **PATCH_READY; local CPU only.** |
| **Index capacity hint** | Positional sampling halved periodic allocation but did not help five native corpus lanes. Uniform hashed *distinct-key* sampling cut 1 MiB stored-ZIP 75.7→19.0 MB, mixed repeated-tail 75.7→9.5 MB, periodic 75.7→1.26 MB. Gzip, ZIP DEFLATE and executable had no material heap reduction; smaller dense random input saw a CPU penalty. **PROMISING if gated on a useful reduction; not selected by default.** |

The optimized bit matcher, seeds and writer produced 72 identical program records
across randomized, periodic and all-zero lanes, all eight phases and three
strides. Checked 4,416 first-mismatch positions. Native range tests varied
member packing and raw/compressed programs, verified full digest and exact crops,
and checked short writes. Ordinary B9WindowCache and native GF2 authority,
shifted program and three real CAS/format/publication process-kill cuts passed.

The composed patch omits speculative capacity hints and fused discovery.
CRC validation and all authority/recipe checks are intact. Phase-A patches
remain as separately reproducible deltas. Live-head and broad mixed client
qualification remain necessary. Bytes are allocation or logical source I/O,
not net storage savings or physical device/remote measurements.

All patch receipts reapply byte-identically. Both CRC alternatives passed race
tests, including 2,560 concurrent native reads and exact single-flight repair of
a deliberately damaged local cache entry. Standalone engine build/vet PASS.
