# LR471: actual bounded manifest reads on ordinary and clustered packs

Built from DF71/72 with LR470's test-only maintenance switch. Two tenant-insertion orders, two offline pack layouts per source, two page sizes, nine paired rounds. Both read arms use the same held descriptors, real pack-file ReadAt, exact codec decoding, header and digest checks, and decode the same timestamps in LIST order. The merge arm charges sorting the page's locator rows. All 144 verified timestamp batches matched the stock read path, and all four stores passed deep verification.

| 1,000-key page | Single calls → merged | Mean file bytes per run | Paired median wall | Merge faster |
|---|---:|---:|---:|---:|
| Lexical, ordinary | 1,000→997 | 91,912→92,082 | 1.15→1.21 ms | 2/9 |
| Lexical, clustered | 1,000→6 | 91,912→91,912 | 1.56→1.14 ms | 8/9 |
| Interleaved, ordinary | 1,000→999 | 94,168→94,243 | 1.20→1.56 ms | 1/9 |
| Interleaved, clustered | 1,000→800 | 94,168→94,168 | 1.29→1.68 ms | 0/9 |

Even the lexical clustered 100-key page (100→1 read) did not show consistent wall benefit. These are warm local file reads, not cold physical I/O or signed response throughput. Do not sort all lists or change default layout. Next test is physical coalescing in existing key order, skipping both sort and look-ahead when adjacent keys do not share a compact window.

Related limits: [ClassVI/FAST ’26](https://www.usenix.org/system/files/fast26-baron-updated.pdf) uses speculative prefetch but gates replies on authoritative metadata; [HARE/FAST ’26](https://www.usenix.org/system/files/fast26-ye.pdf) accounts for CPU and bytes independently. [ByteTier/FAST ’27](https://www.usenix.org/conference/fast27/spring-accepted-papers) is currently cited only for its published abstract and aggregates writes, not this read path.
