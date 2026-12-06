# LR138 full primary sources
- [Kadekodi et al., A Case for Packing and Indexing in Cloud File Systems, 2018](https://saurabhkadekodi.github.io/packing.pdf),
  6 pp., SHA-256 88903b8c7abb55dc888c24e820c17ca2eb5d633da6f74d17390e354041dcc32c.
  Packs immutable small files with offsets. Ours compares filesystem
  allocation and local open counts, not cloud request pricing.
- [Zhang et al., Cheetah, EuroSys 2025](https://www.cse.ust.hk/~kaichen/papers/cheetah-eurosys25.pdf),
  16 pp., SHA-256 8a92a0ffd2571b8a4add3d653fc322b594bdd7db731dfc1d06dd320536fd9b13.
  §§2–4 separate object-level and packed-volume metadata. Do not infer that
  atomic cross-file publication is safe simply because every payload hashes.
- [Pan et al., WOLVES, OSDI 2025](https://www.usenix.org/system/files/osdi25-pan.pdf),
  21 pp., SHA-256 e634c69a2dea6c8fb541e00807cf871201985f2e73b98080d485cc22af8cceab.
  §§2–4 count ordering and I/O separately. Packing doesn't authorize
  moving or eliminating any native ordering point.
- [Wei et al., Partial Compaction in RocksDB, EDBT 2025](https://cs-people.bu.edu/zczhu/files/edbt25-zhu.pdf),
  13 pp., SHA-256 38675b901556f573b47ec4b6fe0cf9077c0ceee766328c4c9441499ac7b3242d.
  Picking granularity changes rewrite cost. Compare contiguous versus
  scattered lifetime overlap before recommending a packed reclaim policy.
- [Huang et al., Sort-Enhanced Compression, FAST 2026](https://www.usenix.org/system/files/fast26-huang.pdf),
  18 pp., SHA-256 223941d786238df1888b79f925ea94a98c524f234d9077397e1d0f5a70a0c187.
  Separates physical placement and independent access. Keep existing
  sealed order, encodings and checksums fixed while varying only bundling.
