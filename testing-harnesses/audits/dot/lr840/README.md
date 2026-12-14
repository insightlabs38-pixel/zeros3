# LR840 · Exact cutoff versus cheap arm ranking

[ZipLLM (NSDI 2026)](https://www.usenix.org/system/files/nsdi26-wang-zirui.pdf)
finds structure-aware XOR particularly effective on aligned numeric
weights. [LoopDelta (TOS 2025)](https://mingzhe-zhang.github.io/publications/tos2025)
evaluates storage with base-read effects rather than delta size alone.
Neither result establishes a safe heuristic for ZeroS3's mixed frame
programs. This holdout tests the distinction directly.

Replayed 52 changed real release members with plain, aligned XOR and
prefix-dictionary raw-DEFLATE arms. Every full reconstruction matched.
A strict incumbent-output cutoff changed no arm winner and saved 18–23%
of input fed to Python zlib on curl and libarchive, 3% on a four-member
CMake control. Not CPU or ZeroS3 throughput. One-byte entropy chose a
worse arm in 50/52 cases, adding 6.3%, 5.3% and 148% respectively.
Level-1 ranking missed two winners and was within 0.9% by bytes on all
three fixtures, but spends a separate encode and has no exact guarantee.
No default change. MA3047 measures the exact cutoff in actual Go frames.

Run `python3 lr840/experiment.py lr803/fixture/{libarchive-3.8.7,libarchive-3.8.9}.tar.gz lr735/fixture/{curl-8.23.0,curl-8.24.0,cmake-4.3.5,cmake-4.3.6}.tar.gz`.

The model receipt uses Python 3.12.16 with zlib 1.3.2.
