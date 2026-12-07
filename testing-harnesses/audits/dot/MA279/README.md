# MA279 complete: direct segment header writes are not an end-to-end win

**NEGATIVE_WITH_EVIDENCE for promotion.** The segment group writer first reserves a shared buffer, creates a temporary 44-byte header for each accepted record, then appends it and the payload. The tested patch writes the same header directly into its final checked range and copies the payload once into its final offset. It preserves aggregate SHA bytes, record/index layout, group-fsync, race/failure ordering and buffer ownership.

Initial native serialization ablation on identical byte buffers saves 22–24% in the 128-byte-record cases, but is mostly neutral for 4 KiB–64 KiB. The direct shape passes byte and record-index equality, exact group-fsync/rollover, native failed-batch and recovery controls, affected race, and unchanged producer/build/vet.

| Full native committed write, 384 objects × six repeats | Direct / stock wall | Stock A/A |
|---|---:|---:|
| 64 B, one client | 1.301× | 1.043× |
| 128 B, eight clients | 1.128× | 1.085× |
| 4 KiB, eight clients | .883× | 1.061× |
| 32 KiB, eight clients | 1.050× | .960× |

Tiny end-to-end write and tail latency did not replicate the serializer-only win. Ext4 timing is noisy, especially p99, but the evidence does not justify default promotion. The native tests created disposable segment stores, checked exact digests and deep Verify. Retain the qualified preview for future packing work; ordinary overlay unchanged.
