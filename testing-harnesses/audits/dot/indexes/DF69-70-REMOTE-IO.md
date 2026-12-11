# DF69/70 remote I/O and planning study

Exact read-only baseline `08fcb4bc81baa544ca6de6cd497847a66afe47a3`.
All actual remote experiments used a local loopback fixture; no public
bucket actions or default policy changes.

- **Pure planning:** [MA1183](../MA1183/RESULT.md) and independently
  qualified [MA1184](../MA1184/RESULT.md) remove legacy binary/hex/binary
  round-trip. [MA1185](../MA1185/RESULT.md) separately removes the same
  conversion inside an observer, with ordered exact root-scope checks.
  [MA1191](../MA1191/PLAN.md) standalone and incremental artifacts qualifying.
- **Sparse cache versus recall:** [LR444](../LR444/RESULT.md) prices
  verified placement traffic under changing hot objects. [LR446](../LR446/RESULT.md)
  finds essentially equal full-stream bytes when both stable bodies fit;
  sparse cache remains cheaper on partial reads.
- **Admission:** [LR447](../LR447/RESULT.md) reproduces persisted peer
  loss after oversize scans. [MA1189](../MA1189/RESULT.md) attributes it to
  speculative inserts and preserves those peers under a test threshold.
  [MA1192](../MA1192/PLAN.md) holds out another corpus and same-object
  revisit before any policy decision. No general tail/throughput claim.
