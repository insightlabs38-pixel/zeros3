# Primary research

- [Shawger et al., XLL: Cross-Layer Logging for Data Deduplication (NSDI 2026), full paper](https://www.usenix.org/system/files/nsdi26-shawger.pdf).
  Their redundant values cross consensus and engine logs. ZeroS3 already
  separates body bytes; this experiment asks whether repeated recipe
  metadata is a remaining duplication source after real sealing.
- [Zhang et al., LoopDelta (ACM ToS 2025), full author paper](https://ranger.uta.edu/~jiang/publication/Journals/2025/ACM-ToS%28LoopDelta%29.pdf).
  Separated logical/physical locality motivates testing overlap and
  rotation, not simply an always-identical recipe stream.
- [Cross-Backup First (2026), full research article](https://www.mdpi.com/2079-9292/15/20/4712).
  Its recipe model motivates retaining the exact fingerprint sequence
  independently of how unique chunks/content are stored. Here the
  alternative encodings price recipe references, not new body deltas.
