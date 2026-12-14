# LR846 · Empty-range proofs for repeated post-delete LISTs

The [2026 RocksDB implementation note](https://rocksdb.org/blog/2026/06/22/range-tombstone-conversion.html)
requires a full merged snapshot before inferring a contiguous dead span.
[Group Cache, SIGMOD 2026](https://people.iiis.tsinghua.edu.cn/~huanchen/publications/group-caching-sigmod26.pdf)
selects minimal reusable query groups and accounts for compaction; its
multi-level I/O win is not a ZeroS3 estimate. [Aeris, SIGMOD 2026](https://people.iiis.tsinghua.edu.cn/~huanchen/publications/aeris-filter-sigmod26.pdf)
shows why repeated empty ranges and skew merit their own controls. GRF's
[version-sensitive shape index](https://people.iiis.tsinghua.edu.cn/~huanchen/publications/grf-sigmod24.pdf)
reinforces the difference between a logical interval and its physical layout.

The DF94 object iterator merges a verified paged base with mutable/frozen
overlays; only the merged stream tells us that no live key lies in a span.
A single overlay's adjacent tombstones are insufficient. A group seek is
also not such a proof: deliberately omitted prefix members may be live.

Run `python3 lr846/replay.py` from the audit root. Across eight lanes,
all 7,680 modeled scans matched sorted visible keys, including a live
interior insertion, mixed writes, and reopen invalidation. A 32-interval
policy admitted only observed runs of 16+ deleted keys. In clustered lanes,
counting each proof hop as one modeled operation, full invalidation removed
69% of operations when stable, 13–15% under writes, and 66% under reopen.
Exact intersection invalidation removed 64–68% under writes; scattered
deletes admitted nothing. Each hop still costs a real reseek, and the
model excludes cache lookup, lock, invalidation and integrity-check costs.

**Hold implementation.** Proof reuse would need an exact namespace view
identity and a complete mutation boundary; an overlay block epoch alone
cannot prove no intervening key change. Do not bypass unread page errors,
or apply the shortcut to verification. Before any live cross-request cache,
measure native dead-run counts, skipped page/check costs, and how quickly
ordinary consolidation removes the opportunity. MA3068 instead tests
per-request seek scratch, without sharing state or skipping new work.
