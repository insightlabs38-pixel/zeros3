# LR1178: overlap-complete wide extrema, not a default change

Read [WideCDC's FAST 2027 prepublication](https://www.usenix.org/system/files/conference/fast27/fast27spring_prepub-udayashankar.pdf), especially §4.1, §4.2, and its dataset table. The comparison against one-byte extrema does not establish an advantage over ZeroS3's frozen CDC. Existing rolling-boundary representations, signed transfer, and compatibility are not changed. The useful new idea is two separate axes: change the extrema representation, then gate the expensive overlapping comparisons without changing any cuts of that representation.

The hosted scalar model is WRAM-shaped, with a fixed 16 KiB initial search region, a 64 KiB hard cap, and overlapping big-endian windows. It compares a 64-position MSB gate against full comparisons. Ten deterministic edit pairs per profile each contain an insertion and changed bytes. Duplicate chunks are confirmed byte-for-byte after hash lookup. This is not the authors' implementation, corpus, SIMD or throughput benchmark.

| Profile | Byte-width reused | 8-byte reused | Chunks (1 / 8) | 8-byte blocks skipped |
|---|---:|---:|---:|---:|
| uniform | 83.1% | 59.9% | 240 / 96 | 77.9% |
| zero-rich | 81.1% | 56.0% | 218 / 89 | 96.8% |
| ff-rich | 20.4% | 78.3% | 244 / 240 | 0.0% |
| mixed | 72.4% | 54.6% | 156 / 86 | 99.3% |

All gated cuts matched the full comparison at each width. The FF-rich profile was the only storage win here, with nearly unchanged chunk counts, but it had zero skipped blocks. Generalizing either gain from that profile to the others is wrong. Other profiles produced much larger chunks at wider widths; compare again at matched size distributions before judging the representation. This test gives selection and equality evidence, not net CPU efficiency.

Related [zcIO FAST 2027](https://www.usenix.org/conference/fast27/presentation/yoon) reinforces how data ownership and alignment determine whether a copy can actually be avoided; its NVMe/TCP remapping does not transfer to Go HTTP/2. The [eBay production study](https://www.usenix.org/conference/fast27/presentation/ahn) motivates foreground p95 during maintenance or concurrency, rather than running an isolated chunker and assuming the service improved. For a native holdout, use pinned Git revisions and Redis/SQLite snapshots with matched average and p95 chunk sizes, then compare physical ext4 pack bytes after pruning, ingest CPU, and signed reads. A format change would require independent approval and migration design; do not promote this model.
