# LR817: what would a location cache still see after the body cache?

[SalesforceDB (CIDR 2026)](https://www.vldb.org/cidrdb/papers/2026/p28-arora.pdf)
uses compact direct-mapped physical-location hints for index-to-row probes.
It validates the hinted key, invalidates on flush, and defers compaction
invalidation until old storage can be recycled. ZeroS3 already has a
verified-body cache in front of most authority piece reads. A hint can only
help residual physical lookups; it must not change copy preference, retirement
rules, fallback, or payload validation. [Endure](https://www.vldb.org/pvldb/vol15/p1605-huynh.pdf)
motivates testing changed workload mixes and memory budgets rather than
fitting one favorable distribution.

The signed lane reproduces the MA2784 request geometry six times using exact
SHA-256 keys of the original three archive inputs. The other lanes are
separate generated 64 KiB-piece traces, not source-derived or signed.
Model: 16 shards, exact door fingerprint/position and entry charge, simple
LRU instead of CLOCK, no throttle/expiration/prefetch, 64-byte charged
hint slots, hash collisions count as misses, global reset at stated
request interval (a deliberately simple invalidation stress, not measured
store churn). Measures demand-level hint opportunities, not time or bytes read.

| Trace | Piece demands | Body misses at 32 MiB | 256 KiB hint hits, stable / reset every 16 requests |
|---|---:|---:|---:|
| Signed geometry | 31,776 | 4,000 | 2,766 / 315 |
| Wide Zipf | 12,288 | 8,484 | 1,805 / 82 |
| Wide uniform | 12,288 | 11,983 | 1,871 / 75 |
| Wide stream | 12,288 | 12,288 | 259 / 0 |

The stable tiny-piece lane sees 25,551 hint hits with the body cache off;
2,766 is only 8.7% of demands with it modeled on. Stable wide traces still
leave an opportunity, but up to 21% of residual misses is not a 21% CPU
claim; the hint avoids routing, not reads or verification. Rapid global
reset largely removes that opportunity. No product change. Next determine
how much routing survives the real body cache and what native publication
events actually invalidate. Reproduce using
`python3 location_residual.py /path/to/three/libarchive/releases`.
