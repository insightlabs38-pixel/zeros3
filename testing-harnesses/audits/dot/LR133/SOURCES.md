The full primary PDFs were downloaded and extracted. The byte layout is a
small ZeroS3 experiment, not a reproduction of the cited systems.

- [Advancing Data Integrity in Linux, FAST 2026](https://www.usenix.org/conference/fast26/presentation/gupta), §§3–6: separates data/checksum movement and distinguishes filesystem/device amplification; hardware protection information is not assumed in this experiment.
- [Fast Integrity Checking for Secure Cloud Storage, ACM TOCS 2026](https://www.quinnburke.net/papers/2026_tocs__dmt.pdf), §§2, 4, 6–7: integrity metadata locality and caching affect amplification; unlike its authenticated tree, a ZeroS3 disk slot is disposable and retested by the actual object reader.
- [Crash Consistency in Block-Level Caching Systems, ATC 2025](https://www.usenix.org/conference/atc25/presentation/duan-shaohua), §§3–6: persistence/order and recovery need explicit independent tests; do not infer crash guarantees here from a successful buffered benchmark.
- [The CacheLib Caching Engine, OSDI 2020](https://www.usenix.org/conference/osdi20/presentation/berg), §§3.3, 5.2: distinguishes application vs device-level cost; size-class/storage alignment changes the tradeoff. Only application-visible ext4 allocated blocks are measured here.
