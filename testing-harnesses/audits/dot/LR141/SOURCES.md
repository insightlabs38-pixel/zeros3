# LR141 primary full text
- [Tang et al., Selective Late Materialization, PVLDB 2025](https://people.iiis.tsinghua.edu.cn/~huanchen/publications/slm-vldb25.pdf),
  13 pp., SHA-256 9ef299885f76a59634652bc64ce2041edc288a74d9bb9a99a0366b88ea2d115e.
  §4 selects materialization points and batches row fetches by locality;
  here all required fields are decoded after LIST selection, and only
  object allocation granularity changes.
- [Yasser et al., Factorized and Vectorized Execution, SIGMOD 2026](https://amine.io/papers/2026-sigmod-ffx.pdf),
  26 pp., SHA-256 dd2754b66262d87e9822bcd90c310281a17a6f1a2cb53b06c4e1b906b885c2c4.
  §§3–5 weigh packed vectors, locality and execution overhead. A page
  with a few output rows may not amortize allocation of a batch.
- [Borowiecki et al., Making Array-Based Translation Practical, 2026](https://borowiecki.dev/pdf/2604.00423),
  15 pp., SHA-256 3c977526d99d042daf6c54f5ed6cea97c3c69ac76719fd07fe4b8b499a3042bb.
  Distinguishes predictable walks from pointer-chasing paths. Our Go
  storage comparison concerns immutable result lifetimes, not a new
  buffer translator or assumed mmap protection.
