# LR243: how much does frame independence cost here?
Six held-out byte streams, four frame widths (4/16/64/256 KiB), with/without a charged 16 KiB dictionary, six real data families, 48 cells and 24,576 byte-exact 4 KiB seeks. Native libzstd 1.5.7, level 3. A plain Zstandard recompression experiment, not a substitute for ZeroS3's exact reconstruction of original incoming compressed bytes.

| Width | Storage premium vs one frame, no dictionary | p95 compressed data + modeled one index entry |
|---|---:|---:|
| 4 KiB | +11.5% to +74.0% | 3,038–8,220 B |
| 16 KiB | +3.8% to +38.2% | 9,065–28,815 B |
| 64 KiB | +3.3% to +19.8% | 26,202–65,554 B |
| 256 KiB | -0.4% to +11.0% | 60,335–251,455 B |

At 4 KiB, a raw 16 KiB disjoint prefix dictionary reduced paid size slightly on four source archive families but increased it on both executables. It worsened paid size on all families at 16/64/256 KiB and increased modeled cold p95 fetch in every cell. No universal tiny-frame or fixed-prefix dictionary default; cache assumptions dominate any advantage. Next compare authentic existing bases or epoch windows without double-counting dictionaries as free storage.

## Literature and scope
- [The Price of Random Access, Sep 2026](https://arxiv.org/html/2609.16731v1) reports 10.06%/6.57% seekable Zstd premiums on its corpus at 4/16 KiB. These new measurements show materially wider workload dependence, not a reproduction or refutation on the authors' corpus. Its self-overlap proof motivated the independent MA458 periodic-copy ablation; a kernel win did not establish a whole-parser gain.
- [blaris, Nov 2026](https://arxiv.org/html/2611.22900v1) resolves dependencies using bounded checkpoints and compressed payload traversal, but its trusted-input omission of runtime checks does not transfer to a general object store.
- [Deterministic LZ-End, July 2026](https://arxiv.org/html/2607.14923v1) studies shortcut structures over a different factorization. The plausible transfer is sparse restart-state indexing, not changing existing Zstandard streams. [Unified two-layer access, June 2026](https://arxiv.org/html/2606.24531v1) addresses an absolute-offset GPU representation, not the byte-identity contract here.
- [Seekable-format specification](https://github.com/meta/zstd/blob/dev/contrib/seekable_format/zstd_seekable_compression_format.md) supplies the index geometry (8 B per record plus 17 B framing, no checksum). The script charges this storage but does not serialize the spec or model a remote service. Fetch is compressed frame bytes plus one modeled lookup entry, with additional full dictionary load for cold; no measured seek latency or caching push-down. The first 64 KiB are excluded from measurements; the dictionary is the final 16 KiB of that disjoint slice, charged once as raw storage.

Recreate the four MA455 byte streams and the two executable samples from MA457/HOLDOUT.md; run block_granularity.py with those six paths using system libzstd 1.5.7. Input SHA-256s and all receipts are in raw/granularity.jsonl.
