# LR137: The existing anchored archive contains reusable pages

**PROMISING for retained object metadata archives, not a checkpoint format
proposal.** In native 4,096- and 16,384-object J1 fixtures, key-local edits
can shift every flat V4 page while the existing content-addressed archive
keeps most leaves. Internal archive pages are counted separately.

| Profile, 16,384-object fixture | Flat object bytes reused | Anchor leaf bytes reused |
|---|---:|---:|
| Early insert | 0.0% | 99.60% |
| Boundary churn | 0.0% | 96.54% |
| 32 hot-key updates | 49.33% | 99.23% |
| 32 scattered updates | 64.70% | 85.89% |
| Append 32 | 99.10% | 99.59% |
| No-op | 100.0% | 100.0% |

Two input seeds × four transitions per case. At 4,096 objects, scatter
reused only 56.56% of anchored leaf bytes, and some small archive roots
reused no internal bytes. Histories in these fixtures typically fit one
mutating page; the anchored format represents visible objects only.
All 96 main and 32 export transitions adopted their V4 generation and
passed exact object, deletion and archive checks.

**Actual ext4 allocation, five retained archives.** Packed-by-SHA early
insert at 16,384 objects: 6.16 MB → 1.32 MB; loose files 2.09 MB. Scatter:
6.16 MB → 2.00 MB packed; loose files 3.13 MB. At 4,096 objects and scatter,
1.56 MB → 0.90 MB packed, but loose already 1.40 MB. All 40 archives
reconstructed byte-for-byte by a separate process with no writer index.
Most packed cases use more space than retaining just the latest archive.

This is an offline pack, not a live checkpoint: full archive generation
still costs roughly 15–20 ms at 16,384 rows. It has no garbage collection,
atomic namespace publication, persisted locator, or sealed journal proof.
A production candidate must separately address history and manifest
binding, reclaim bytes when generations expire, and measure read
amplification plus latency. See [sources](SOURCES.md), [recipe](REPRODUCE.md)
and [physical receipts](raw/packed.jsonl).
