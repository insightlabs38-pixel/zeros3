# LR525: compression frames, transfer pages, and object requests are different units

- Prammer et al., [CIDR 2025](https://www.vldb.org/cidrdb/papers/2025/p19-prammer.pdf), separate pruning metadata from compression partitions. Their column predicates are not byte ranges, but the design question transfers: size the restart, index, and remote page independently.
- Arora, [S2 production write-up, Nov. 2026](https://s2.dev/blog/segment-packing), packs quiet streams together and caches packed reads as exact ranges. Their very high PUT savings are from streams, not a ZeroS3 prediction. This suggests testing whether cached transfer granularity, not codec width alone, erases benefits from narrow authenticated records.
- Jiang et al., [VLDB ADMS 2026](https://vldb.org/2026/Workshops/VLDB-Workshops-2026/ADMS/ADMS26_7.pdf), find separate crossover points for block size, codec and queue depth on hardware. No accelerator is assumed here; report response CPU and tail separately rather than converting bytes to time.
- Tu et al., [FAST 2026](https://www.usenix.org/system/files/fast26-tu.pdf), use selective admission to get more from a small fast tier. Mirroring storage blocks is different from changing restart width. High hit rates should justify distinct cache controls, not a global smaller-frame default.

Use `frame_cost.py` with the MA1572 and MA1575 receipts to weight actual
allocated cold-pack bytes, returned bytes, and GETs separately. It is
a sensitivity model, not a provider quote or a forecast; local
sidecars, persistent cache, migration and CPU are not priced here.
Pass your own cost weights and request counts for one pricing horizon.
For the 64-query cached sparse receipt, 32 KiB saved 65,536 returned
bytes but added three GETs. That retrieval benefit turns negative
when one GET costs more than ~21.8k returned-byte equivalents, before
charging the additional 61,440 allocated pack bytes. The equivalent
16 KiB cutoff is ~27.3k, with 139,264 more allocated pack bytes.
With cache disabled both widths save substantially more returned
bytes with the same sparse GET count. A small cacheable or already
hot range is not the same workload as an uncached range.
