# LR40: Packed optimizer-cache frames

**Verdict: PROMISING, prototype only.** Eight complete primary PDFs (148 pages) led to native frame capture, exact lookup, native warm bridging, physical cleanup and a held-out retention model. Tested closed DF39 `a87a40f288f58495b4ec8049522ff31cd2fb4d43`. No authority payload, default or production cache format changed.

| Captured native cache | Loose files / MB | Immutable 256 KiB packs / MB |
|---|---:|---:|
| DF32 | 177 / 1.07 | 2 / 0.459 |
| Text-wide | 3,434 / 16.63 | 18 / 4.51 |
| Ladder-wide | 4,546 / 21.98 | 24 / 6.04 |
| Group-true | 553 / 2.55 | 4 / 0.831 |

Every frame remained byte-identical. The gains are mostly avoiding a 4 KiB allocation for each file, not better compression. In a whole-trace checksum-matched lookup kernel, ladder was 6.58 µs/key loose, 3.28 µs with per-read pack opening, and 0.86 µs with held pack files and a sorted index. This kernel excludes cache recency updates and planner/decoder work.

- **The real warm planner can use these frames.** Three matched pairs each for DF32, text and ladder used the existing decoder, identical hit counts and plan hashes, and no loose rewrite. Ladder warm time median was 321 vs 422 ms (paired ratio 0.81, range 0.69–0.86); its one-time attach median was 0.62 ms. Text median paired ratio was 0.82 but some runs regressed. The read-only bridge does not claim packed eviction, mixed-cache accounting or persistent recency.
- **Reclamation depends on placement and survival.** The ladder native-order bounded-retention control punched only pages with no live frame, from 6.04 MB down to 0.651 MB including the persisted mask, with zero live-frame rewrites. Compaction used 0.287 MB but wrote 0.283 MB and temporarily held both representations. One tiny survivor per segment stranded about 0.487 MB after punching versus 0.029 MB compacted. All live frames matched after reopen and all dead keys missed. The original cache would still charge roughly 6.01 MB against its budget after these holes, so a true packed budget needs separate accounting.
- **No eviction-policy winner.** Across 864 completed-pass replay cells and 400 exact suffix checks, grouping and history changed which policy held useful bytes. At 1 MiB on the ladder bounded-to-full shadow, loose LRU hit 183/4,190; native pack FIFO hit 2,156; recent-member pack LRU only 913; per-key packed rewrite hit 2,064 and required 1.04 MB of rewrite. On full-to-bounded, those four all hit 69/100. This model does not include stock in-pass working-set protection or demand-driven regeneration, and hit counts weight requests, not encodes.

Race and vet passed for the independent pack/clean code, and the actual native DF32 bridge passed race. Both lab diffs reconstruct the tested source. The experiment measures host filesystem blocks, not NAND writes, and does not qualify crash durability or background compaction.

[Method and limits](METHOD.md) · [Full-paper sources](SOURCES.md) · [Reproduction](REPRODUCE.md) · [Native bridge](raw/bridge-pairs.tsv) · [Physical cleanup](raw/clean-pairs.tsv)
