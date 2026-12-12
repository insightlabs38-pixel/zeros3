# MA2115: expense of exact producer-source identity

The pinned Go engine is 4,981,266 bytes. Its source verifier hashes
exact canonical tokens after omitting two generated stamp blocks.
Factor two independent changes: omit both disjoint blocks in one
sized copy rather than copying the whole input twice; batch the same
SHA stream. Missing or overlapping markers keep sequential fallback.
Every digest matches the baseline on the original source, a normal
comment edit, semicolons, and a literal longer than the batch buffer.

| Mode | Allocated bytes per hash | Paired CPU ratio | CPU wins |
|---|---:|---:|---:|
| Stock | 22,256,448 | 1.000 | 0/7 |
| One copy | 16,063,296 | .702 | 6/7 |
| Batch writes | 21,912,116 | .884 | 4/7 |
| Both | 15,718,960 | .757 | 6/7 |

Seven rotated pairs with four hashes per arm each. Digest verification
normally runs once per process; this is not per-request or optimizer
throughput. The independent small copy change merits qualification.
Batching was mixed and adds code, so it is not part of the clean patch.

[Go's scanner specification](https://go.dev/pkg/go/scanner/?m=old)
explains semicolon tokens; the scanner remains the same.
[IRHash, ATC 2025](https://www.usenix.org/system/files/atc25-landsberg.pdf)
helps separate fingerprint overhead from saved work, but offers no
reason to change ZeroS3's established source-equivalence rule.
