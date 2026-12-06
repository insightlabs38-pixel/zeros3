# LR143 sources

- Xufeng Yang, Tingting Tan, Jingxin Hu, Congming Gao, Mingyang Liu,
  Tianyang Jiang, Jian Chen, Linbo Long, Yina Lv, and Jiwu Shu,
  [Nemo: A Low-Write-Amplification Cache for Tiny Objects on Log-Structured Flash Devices](https://arxiv.org/html/2603.09605v1),
  ASPLOS 2026 / arXiv v1. Full HTML also opened in the cloud browser.
  §§3–5 and Fig. 7 separate logical hash sets from physical write/evict
  units to amortize grouped writes; treat their Bloom-driven lookup and
  ZNS erase behavior as non-transferable to ZeroS3's exact CRC and ext4
  model. The warm buffer and membership index carry real overheads.
- Sara McAllister, Yucong Wang, Benjamin Berg, Daniel Berger, George
  Amvrosiadis, Nathan Beckmann, and Gregory R. Ganger,
  [FairyWREN](https://www.cs.cmu.edu/~beckmann/publications/papers/2025.tos.fairywren.pdf),
  ACM TOS 2025, [DOI](https://doi.org/10.1145/3718390), full author PDF.
  §§3–5 and Fig. 7 distinguish application writes, device writes, cache
  hit ratio and erase-unit occupancy; longer-lived and short-lived
  data are separated. Here separate local code write volume, ext4
  blocks and remote misses. Do not infer NAND writes or wear.
- [Rearchitecting Buffered I/O in the Era of High-Bandwidth SSDs](https://www.usenix.org/system/files/fast26-zhan.pdf),
  Zhan et al., FAST 2026, full conference PDF; §§3.3–3.4, Algorithm 2
  and §5. Its fine write granules are coordinated with aligned
  writeback; merely issuing coarser syscalls does not ensure less
  physical device work. ZeroS3's candidate is offline range
  reclamation with no new OS buffer or SSD scheduler.
- [Cheetah](https://www.cse.ust.hk/~kaichen/papers/cheetah-eurosys25.pdf),
  Yiming Zhang et al., EuroSys 2025,
  [DOI](https://doi.org/10.1145/3689031.3696080), full author PDF.
  §§2–4 articulate metadata ordering constraints and use explicit
  authority/generation separation for immutable objects. A cache tag
  may refuse a hit but cannot supersede ZeroS3 payload authority.
- [Linux manual: fallocate(2)](https://www.man7.org/linux/man-pages/man2/fallocate.2.html),
  official man-pages project: distinguish retained file size, zero
  partial blocks, and released complete blocks. Use inward-rounded
  ranges and validate that no survivor shares any reclaimed block.

Searches focused on physical units, partial-page metadata writes and
cache write amplification. Sources establish mechanisms and constraints,
not our measured numbers; no paper text or code was copied.
