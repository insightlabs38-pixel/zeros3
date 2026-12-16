# MA4442: genuine signed overlap/disjoint readback
Replayed two mutation-free IBM excerpt objects (27 preserved ranges), with
deterministic synthetic payloads, exact inclusive offsets and condensed
timing. Genuine paired loopback S3 offload: two packs, ~77.4 MB verified.
Each full replay signed and byte-exact, ordinary and race. With fixed
zero additional ahead, 102,980,244 physical GET bytes and 79 GETs in both
ordinary trials, for 134,064,896 requested logical bytes. With 4 MiB
fixed ahead: 113,616,124–113,714,428 bytes and 70 GETs. Approx. 10.3–10.4%
more bytes for 11.4% fewer GETs. Zero ahead still has engine baseline
fill behavior; it is not a no-prefetch or no-cache baseline.
No rate pacing, latency, remote device/backend cost or default claim.
Outcomes are consistent directionally with LR1060's byte-accounting
warning but the real storage frames and prefetcher are not the LR model.
