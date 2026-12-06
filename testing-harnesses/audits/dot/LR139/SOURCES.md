# LR139 primary sources
- [Zhang et al., SkySync, FAST 2026](https://www.usenix.org/system/files/fast26-zhang-zhihao.pdf),
  17 pp., SHA-256 a89a2550861e97091cd3c7261b7ad78e1f72007728cdb78c8167337fcb9029a7.
  Reuses existing digest metadata while accounting for boundary mismatch.
  Exact native pages supply candidates here; proof still requires equality.
- [Wang et al., CoFS, FAST 2026](https://www.usenix.org/system/files/fast26-wang-li.pdf),
  10 pp., SHA-256 9bf801da1786f49cc248c243d9f6fd45a7f596a064cc5c3d080a146a3d7e2f6d.
  Co-designs immutable physical metadata and lookup index at image-build time.
  An ext4 offset is not a stable content identity across V4 publications.
- [Zhao et al., WipDB](https://ranger.uta.edu/~sjiang/pubs/papers/zhao21-WipDB.pdf),
  12 pp., SHA-256 02655864f3eb2ee0a72f30b5838dc7bade7f242c9224e10c1bb54045d05a468b.
  Stable key distributions can bound writes in its own design; include
  concentrated, scattered and append cases, not a single favorable stream.
- [Deng et al., Compaction-Aware Flash Memory Remapping, 2025](https://pmc.ncbi.nlm.nih.gov/articles/PMC12195135/),
  open full HTML. §§4.3–4.5 separate a logically unchanged block from its
  eligibility for physical remapping, and discuss fragmentation tradeoffs.
  Their flash-translation changes are not available in the tested ext4
  filesystem, so do not transfer reported write-amplification gains.
- [Linux FICLONE/FICLONERANGE semantics](https://man7.org/linux/man-pages/man2/ioctl_ficlonerange.2.html).
  Check operation support and range alignment on the actual mount. A
  successful copy_file_range does not prove sharing or physical writes saved.
