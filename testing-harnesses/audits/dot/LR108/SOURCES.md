# Primary literature reviewed

- [SkySync, FAST 2026](https://www.usenix.org/system/files/fast26-zhang-zhihao.pdf):
  uses checksums/digests already maintained by the storage layer for sync
  instead of recomputing. The transferable idea is not to repeat
  deterministic decoding while keeping identity and integrity proofs.
- [ParaSync, FAST 2026](https://www.usenix.org/system/files/fast26-zhang-zhihao-parasync.pdf),
  §§2–3: profiles chunking, matching and reconstruction separately and
  breaks an all-or-nothing matching stage. ZeroS3's existing ordered
  archive retains its global inventory requirement; fold exact digests
  before materializing repeated occurrences.
- [GogetaFS, FAST 2025](https://www.usenix.org/system/files/fast25-pan.pdf),
  §§2–3: measured repeated metadata upkeep independently from the
  fingerprinting cost and merged related mappings. ZeroS3 must retain
  cryptographic identity and its existing format validation.
- [LoopDelta, ACM TOS 2025](https://ranger.uta.edu/~jiang/publication/Journals/2025/ACM-ToS%28LoopDelta%29.pdf),
  §§3.1–3.2: adjacent versions help locality but reverting to older
  versions breaks simple recency assumptions. Use repetition and
  both-direction distribution drift as controls; no similarity heuristic
  may change the exact inventory.
- StreamDedup (ACM 2026) surfaced in discovery; the publisher's full
  text did not open here and was not used as supporting evidence.
