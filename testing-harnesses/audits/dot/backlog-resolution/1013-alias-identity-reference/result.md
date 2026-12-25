# 1013 — exact fork identity metadata reference

Actual native same-store ordered forks of 2,001 HDFS/source objects each from pinned immutable source snapshot; original fork identity manifests are genuinely different. Every source and destination native manifest was read and SHA verified. Compact exact raw-manifest deltas and framed group records recreated all 4,002 original destination manifests byte-for-byte, including actual original UUID and SHA, and passed native manifest decoding. Repeated for groups of 1/16/64/256, then original 4,002 manifests reproduced from the reopened original snapshot after independent source updates and destination overwrites/deletes; native deep passed. All rows used sparse deltas, zero raw fallback.

| Fork | Native incremental physical allocation | Actual full destination raw manifests | Sparse delta payloads | Group 1 allocated | Group 16 | Group 64 | Group 256 |
|---|---:|---:|---:|---:|---:|---:|---:|
| fork1 | 663,552 | 172,349 | 44,247 | 274,432 | 151,552 | 139,264 | 135,168 |
| fork2 | 659,456 | 172,349 | 44,240 | 274,432 | 151,552 | 139,264 | 139,264 |

Actual group64 sidecar file allocation totals 278,528 B versus 1,323,008 B native initial fork increment (~79% lower incremental metadata reference), excluding original required source snapshot and any destination overlays or additional indexes. Do not claim complete mutated-store equivalence. Full group64 verification including verified base reads 13–14 ms in these two fixtures, encode13–15 ms; group1 costs ~358–377ms encode and is larger than original raw manifest bytes. Group256 slight size gain but full read latency/point overfetch tradeoff remains.

The specific 119 different-destination-identity gap is resolved at exact raw-record reference level without synthesizing or sharing identity. However current test wrote the framed sidecar files and verified the equivalent in-memory group objects; it did not parse those files after restart as the authority. Need actual framed sidecar reading from persisted bytes and independent exact point or full replay, no mutable live lookup replacement. Native full fork manifests remain in the test, not a true alias-only store. Base snapshot pinning, full descendants/history/version behavior, root/graph integration, materialization, physical reclamation remain open. No production patch.
