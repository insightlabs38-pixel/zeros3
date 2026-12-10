# MA795: SST read savings reach representation construction, not replay

Closed DF63 in one binary, MA787/793 modes off/on, four exact SST files. Both modes emitted byte-identical recipes and component bytes/digests. Native representation replay and four seek ranges matched the original assets. Admission counters prove the read-only decoders were used during actual reconstruction-plan construction and not invoked during whole/range replay.

| Pinned SST | Construction CPU | Construction allocated bytes | Replay allocated bytes |
|---|---:|---:|---:|
| RocksDB LZ4 | 0.875 | 0.785 | 1.000 |
| RocksDB LZ4HC | 0.939 | 0.788 | 1.000 |
| RocksDB Zstd | 0.525 | 0.440 | 1.000 |
| Pebble Zstd | 0.719 | 0.407 | 1.000 |

Nine interleaved rounds of three actual operations. Construction allocation savings were 9/9 across all fixtures; CPU contrasts were noisier, most pronounced on the Zstd cases. Existing representation replay stayed outside the changed path; do not read its noisy timing ratios as an intervention. No full service throughput or on-disk compression improvement.
