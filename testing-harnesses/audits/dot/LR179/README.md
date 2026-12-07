# LR179: Parallel sync scan, or only parallel digesting?

**Keep native boundaries.** The last 16 bytes suffice for both native Gear
cut masks. Precompute strong and light anchors in independent warm-overlap
shards, then apply the exact minimum/target/maximum rule in order. A
per-shard anchor bound falls back to native instead of dropping candidates.
The useful alternate arm leaves the entire boundary walk native and
parallelizes only SHA-256 on immutable, already-resident byte ranges.

| 12 MiB resident file | Four workers, anchors wall / CPU | Native boundaries + four hash workers wall / CPU |
|---|---:|---:|
| Random | .499 / 1.853 | .492 / .920 |
| Periodic | .483 / 1.736 | .540 / .945 |
| Engine source | .499 / 1.794 | .525 / .933 |
| Go executable sequence | .765 / 2.376 | .518 / .954 |
| Mixed | .825 / 2.579 | .487 / .975 |

Ratios to current streaming native scanner, five paired rotations in
confirmation. The in-memory serial boundary+hash arm was .919–.941× wall.
Native digests and boundaries match in every measured output and all 84
short-tail/shard/bound checks. The extra full-byte Gear work makes the
anchor strategy unattractive for shared CPU. Hash-only is a lead for a
bounded file-stream handoff, not a measured signed sync speedup.

- [ParaSync, FAST 2026](https://www.usenix.org/system/files/fast26-zhang-zhihao-parasync.pdf)
  motivates treating chunking, matching and transfer as separate stages.
- [SkySync, FAST 2026](https://www.usenix.org/system/files/fast26-zhang-zhihao.pdf)
  reuses storage checksums where its transform permits it. Do not substitute
  an unrelated checksum or metadata for native SHA-256 identity.
- [StreamDedup, 2026](https://spcl.ethz.ch/Publications/.pdf/2026_jiayong_streamdedup.pdf#page=10)
  separates hash generation from metadata lookup and movement.
- [Cross-Backup First, 2026](https://www.mdpi.com/2079-9292/15/20/4712)
  prices reuse across backup order. Occurrence and transfer savings do
  not eliminate the first local read on an ordinary file.
