# MA1234: four-slot signed replay removes part-sized allocations

**Outcome: continue as a memory candidate, not a speedup.** Six-part real archive composite, 98,439,710 bytes, more than one wave with four simultaneous signed requests in both arms. Three interleaved pairs. Each completed object matched full signed readback SHA-256 `d07ba508e149489579e14ff08e36bbe92455b07fd0257c204a7b91a1406458c9`; each path read exactly 196,879,420 source bytes and declared 98,439,710 request payload bytes across six parts. The origin and client ran in the same process. There were no transport interruptions or policy changes in this test.

| Metric | Stock buffered median | ReaderAt median |
|---|---:|---:|
| Process allocated bytes, pre-hash through completion | 221,843,768 | 123,430,192 |
| Pre-hash elapsed | 70.0 ms | 147.1 ms |
| Pre-hash through completion | 554.0 ms | 557.3 ms |

All three paired process allocation ratios were 0.552–0.564×. The candidate's pre-pass computes both whole and per-part digests before upload; stock hashes each part later as it is sent. Paired completion time was 0.91×, 1.84×, and 1.10×. The delayed iteration remains in the receipt, and the sample does not support a throughput improvement. Source read count did not go up in this positive path. The process measure includes loopback origin allocations; it is not client peak RSS or memory on a remote endpoint.

The reader-backed sender is test-only, starts and completes with the normal signed control requests, and retains source descriptors through standard body closure. This does not qualify retry, status/stat parity, or publication/retirement lifecycle. The next useful split is an isolated client allocation measurement and an overlap trial only where the upload object key is already known, without moving the verification/publication barrier or changing the bundle naming contract.
