# LR98 primary sources

- [ParaSync, FAST 2026](https://www.usenix.org/conference/fast26/presentation/zhang-zhihao-parasync)
  ([full paper](https://www.usenix.org/system/files/fast26-zhang-zhihao-parasync.pdf)).
  Its separation of detection from strong verification motivates
  scheduling independent blocks without weakening checks. Its
  rolling/CRC combination does not apply to concatenating SHA-256
  results or changing the persisted journal block layout.
- [Advancing Data Integrity in Linux, FAST 2026](https://www.usenix.org/conference/fast26/presentation/gupta).
  Layered integrity motivates retaining the journal's entire proof
  and frame CRC while measuring resource cost independently.
- [RocksDB full-file checksum design](https://github.com/meta/rocksdb/wiki/Full-File-Checksum-and-Checksum-Handoff).
  Distinguishes full-file proof, block checks and custody handoff.
  The tested scheduling alternatives read every required local
  byte. No checksum handoff or weaker journal agreement.
- [Go SHA-256 standard library](https://pkg.go.dev/crypto/sha256).
  Use the same algorithm and block boundaries for all arms. The
  pinned Go 1.27 amd64 source gates SHA-NI on CPU features; the
  additional GODEBUG=cpu.sha=off experiment disables only that
  dispatch, not the digest or all acceleration.
