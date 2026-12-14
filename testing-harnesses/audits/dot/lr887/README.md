# LR887: Copy-on-write roster leaves can trade writer work for snapshot debt

[Scaling Linearizable Range Queries, 2025](https://www.mdpi.com/2073-431x/14/9/381)
and [Bundled References](https://arxiv.org/abs/2201.00874) separate
an ordered read snapshot from concurrent updates. Here a throwaway
model copies one compact identity leaf and the small directory per
edit. It does not implement either concurrency algorithm or retain
ZeroS3 upload/part pointers. Use real curl/libarchive path rosters
and synthetic upload IDs, edits, tenants and in-flight readers.

Per case, apply 512 inserts/deletes while retaining up to two older
roots across 64–128 edit pairs. Across the eight cases, 11,264
first/marker page checks matched exactly, including old views.
The p95 touched five leaves for the mix of 1/32/1,000 rows,
excluding directory binary-search comparisons.

| Roster | Extra bytes from two held roots, clustered / spread |
| --- | ---: |
| curl 4,815 | 49 / 911 KB |
| curl 52,965 | 65 KB / 3.51 MB |
| libarchive 1,772 | 51 / 398 KB |
| libarchive 19,492 | 61 KB / 2.85 MB |

Copying identity bytes in the large curl view costs ~32 KB/edit
in this model, roughly one full compact rebuild every 175–178
edits. Small libarchive breaks even every 7–8 edits, making a
rolling tree unattractive there. A fixed 32-event full rebuild
control is only a reference point, not the MA3239 coalesced delta.

Sparse writes across many leaves can retain more than the entire
current arena even with just two readers. Do not install permanent
per-bucket copy-on-write trees from these counts. An experimental
native version would need an explicit bound and an uncached
fallback, stable holder semantics without retaining request state
across pages, and real writer latency measured under those bounds.
No RSS, contention, or lock-free claim. Run `python3 lr887/cow.py .`.
