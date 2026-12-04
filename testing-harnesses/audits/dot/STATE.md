# ZeroS3 Dot research state

- Status: ACTIVE MA31. Run token: 8fad208e01c4093ef9d2f28a. Heartbeat: 2026-12-04T22:45:50+0000. Lease until: 2026-12-04T23:30:50+0000.
- Source: tested DF37 d168103a8cfccac9ca1e5a5ae8bb4426bd7b6356; SHA256 24a0756aa5f1af7bba90a06d34e568363ca84052a280a5da12542ac1ceabdad1. Primary range 60813–62670 Merkle through repCandidate. Exact declaration delta since DF33 preserved.
- Profile, fixture hashes, original/control timing and executable read-ahead plus scan diffs are durable in MA31. The stock/control exact tests agree on recipes, closure and complete bytes. Read-ahead is not universally faster; SHA-256 scan allocs improve but mixed hash-1 timing needs caution.
- Next resume independent decoder, fixed keys, ELF, TAR, Zstd, stack/preorder and scratch pairs on the same pin, then combine only supported changes and qualify physical/GC behavior. Publish only to audit/dot.
