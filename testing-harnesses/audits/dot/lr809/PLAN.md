# LR809 — Exact compact resident locator bucket boundaries

[Comparative compressed/learned index study (SEA 2025)](https://drops.dagstuhl.de/storage/00lipics/lipics-vol338-sea2025/html/LIPIcs.SEA.2025.5/LIPIcs.SEA.2025.5.html)
finds that compressed integer indexes can trade slower access for
space. [PtrHash (SEA 2025), §3.4](https://drops.dagstuhl.de/storage/00lipics/lipics-vol338-sea2025/html/LIPIcs.SEA.2025.21/LIPIcs.SEA.2025.21.html)
uses cache-line-local exact offset decoding. [LICO (SIGMOD 2026)
author implementation](https://github.com/xianyuzhuruc/LICO) uses
small blocks for compressed posting-list access. Transfer the locality
idea, not the model or SIMD dependency.

ZeroS3's resident bucket ends already form a monotone sequence.
Try one uint32 anchor per 32 positions with uint8 or uint16 local
offsets, and retain a wide exact table if any group exceeds a narrow
bound. Verify every boundary and compare actual native fingerprint
span queries on small and naturally persisted million-row runs.
Price retained bytes, negative/mixed/real-hit query cost, and saturation
fallback. No change to the run file format or checksum.
