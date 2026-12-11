# MA1380: URL-encoded LIST sizing and shape controls

Direct warm handler replay on DF71/72 + MA1375; no final wire/pooling changes. Compare the stock cap estimate, counting all encoded key bytes, and a bounded eight-key sample that only activates exact counting on heavy escaping. Seven counterbalanced rounds, 24 responses per arm/round; all 2,520 responses matched full reference digests.

| Lane | Baseline median alloc / wall | Exact URL prepass | Sample-gated |
|---|---:|---:|---:|
| Unicode-heavy URL | 2.82 MB / 2.22 ms | 1.04 MB / 1.98 ms | 1.04 MB / 2.00 ms |
| Isolated long escaped tail | 683 KB / 1.24 ms | 413 KB / 0.82 ms | 683 KB / 0.98 ms |
| Long URL-safe | 781 KB / 1.25 ms | 756 KB / 1.52 ms | 781 KB / 1.27 ms |
| Ordinary short URL paths | 309 KB / 0.45 ms | 309 KB / 0.46 ms | 309 KB / 0.46 ms |
| Unicode XML without URL encoding | 1.26 MB / 1.36 ms | 1.26 MB / 1.34 ms | 1.26 MB / 1.52 ms |

Sample gating avoided the clear long-ASCII CPU cost but missed the isolated heavy tails. The ungated estimate improves those tails, but is not appropriate as a default. Timing differences on untouched paths are noise. Try a cheap length-weighted tail signal as a complement and validate signed/control timing before selecting.
