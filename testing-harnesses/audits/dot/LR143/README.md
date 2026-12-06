# LR143: Reclaim interior blocks without adding cache files

**PROMISING primitive; no live engine change.** Invalidate only known
retired cache markers, then punch only complete filesystem blocks
strictly inside retired slot spans. Merge adjacent retired byte spans
*before* inward alignment; this releases blocked boundary sectors
without covering any live slot. MA217's separate aligned tag sectors
let each reclaimed data page release all of its full 16 KiB.

| Ext4 source-byte fixture | Inline individual | Inline merged | Aligned tags merged |
|---|---:|---:|---:|
| Dense, 144 adjacent retired | 1,765,376 B / 144 calls | 2,355,200 B / 1 | 2,359,296 B / 1 |
| Dense, 128 interleaved | 1,568,768 B / 128 | 1,568,768 B / 128 | 2,093,056 B / 128 |
| Bursts, 144 middle retired | 1,773,568 B / 144 | 2,289,664 B / 18 | 2,359,296 B / 18 |
| Irregular, 120 retired | 1,474,560 B / 120 | 1,482,752 B / 118 | 1,966,080 B / 118 |

Marker-only released zero blocks. 432 controlled native file/retirement
cells yielded 222,048 exact survivor, miss and refill checks on two
pinned payloads. Cross-policy survivor SHA matched in every fixture.
Logical file length stayed sparse; these are fsynced ext4 allocation
receipts, not SSD write counts or a concurrency claim.

**Pressure model:** at 4 MiB on LR82's single-object trace, segmented
64-page and in-place aligned-tag variants both miss 31.29 MB on the
first pass; inline clipping misses 31.90 MB and leaves 118,784 B
stranded versus 8,192 B aligned. On the 19-object trace, inline clips
leave 548,864 B stranded and aligned clipping 69,632 B, but both
still miss more than whole-file (54.44 / 53.11 vs 49.43 MB).
Efficient physical reclamation is not an admission policy.

4 primary papers plus Linux syscall documentation. 90 model cells
treat exact byte-block ownership as a separate, nonfree oracle and
do not simulate ext4 extent metadata, handles, network coalescing or
live write ordering. Promotion needs a bounded reclaim lease that
serializes writes with punching and a verified after-restart
ownership source. Do not punch real authoritative pack files.

[Mechanisms and sources](SOURCES.md) · [Reproduction](REPRODUCE.md)
