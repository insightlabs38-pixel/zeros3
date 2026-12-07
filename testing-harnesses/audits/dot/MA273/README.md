# MA273: reuse a freshly hashed only chunk as the serial object SHA

**EFFECTIVE on true one-chunk serial ingest.** The existing CDC reader can prove EOF has been observed and no unread bytes are buffered immediately after returning a chunk. When that is also the first freshly hashed chunk, its SHA equals the entire object's SHA. The selected branch saves the redundant full-body hash. A declared length is not trusted. Empty, multiple chunks, unknown end, source-reuse proofs and the parallel ingest path keep their original whole-object hash. MD5 ETag calculation, content-addressability, conditional guards and staging publication are unchanged.

| Warm-pool confirmation, 17 rounds / two EOF reader styles | Candidate / stock | A/A |
|---|---:|---:|
| Empty | 1.000–1.006× | .996–1.001× |
| 4 KiB, one chunk | .785× | 1.004–1.010× |
| 16 KiB−1, one chunk | .769–.770× | .999–1.008× |
| 64 KiB fixture, one chunk | .799–.807× | .989–.994× |
| 256 KiB fixture, five chunks | .989–.994× | .994–.999× |

Cumulative heap unchanged in warmed controls. These measurements are in-process serial ingest with chunks already present, not network, fsync or pipelined throughput. First discovery had unwarmed empty-cell noise from the chunk pool; separately primed confirmation resolves it. No claim that every 64 KiB body has one chunk.

Exact normal/race tests cover size-hint mismatch, EOF accompanying data, unknown-length style, upstream known content, correct and incorrect expected object digests, ETag and chunks, native streaming errors and affected pipelined controls. Producer identity, standalone build and vet are unchanged. No storage or wire format change.
