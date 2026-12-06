# LR135 primary literature
Full publisher or author PDFs fetched and text-extractable; archived links
and checksums, not copies. PDF page counts include any cover/front matter.

- [Zhan et al., FAST 2026: Rearchitecting Buffered I/O in the Era of High-Bandwidth SSDs](https://www.usenix.org/system/files/fast26-zhan.pdf),
  18 pp., SHA-256 f36d26d9491ac6acc094a229a4727dede2ac88add36bdeedbc2ef617de97fe8a.
  §§3.2–3.5 partition write buffering and retain the read page cache.
  Their device throughput and alignment results do not predict the optimum
  size of an extra userspace copy. Keep read size separate from verified bytes.
- [Meignan–Masson et al., FAST 2026: uCache](https://www.usenix.org/system/files/fast26-meignan-masson.pdf),
  21 pp., SHA-256 91dd9da3500b73b0ef2861d2e9dccecdb03ac790fe22cb15b6a007886e288f07.
  §§3, 5.4 and 6 co-locate policy with cache management and demonstrate
  workload-aware prefetch. ZeroS3 can discriminate replay span and format
  without a unikernel; its ext4 page cache remains active in all lab arms.
- [Pang and Wang, SIGMOD 2026: Reducing Tail Latency in Storage-Disaggregated Database Systems](https://cs.purdue.edu/homes/csjgwang/pubs/SIGMOD26_RaaS.pdf),
  26 pp., SHA-256 7b761d5ad70aa6d0ee3532a69fcc63950cca9c7dc17b172c2aaad0b7572dfa07.
  Background and on-demand effects differ: related log chains can be shortened
  before they hit foreground reads. Our adopted checkpoint limits application
  of old frames but still proves the preceding bytes. Replaying fewer rows
  is not evidence of a proportional drop in prefix verification cost.
- [Shirwadkar, Kadekodi and Ts'o, ATC 2024: FAST COMMIT](https://www.usenix.org/system/files/atc24-shirwadkar.pdf),
  16 pp., SHA-256 a468f08604c3bc67f8b4483e9bb95391b39f7b2d7032b0ad0380f9e24cc44ae9.
  §§5.1, 5.4–5.7 and 6 distinguish compact logical logging, inline commit,
  recovery guarantees, and fallback to JBD2. LR135 changes none of these
  guarantees and does not equate the ext4 journal to ZeroS3's log.
