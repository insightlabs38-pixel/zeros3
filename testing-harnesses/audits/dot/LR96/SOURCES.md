# LR96 primary sources and transfer

- [The Price of Random Access: Measuring Block Granularity Across
  Four Compressed Formats (September 2026 preprint)](https://arxiv.org/abs/2609.16731).
  Its structural treatment of self-overlap as periodic data rather
  than a serial byte dependency motivates the two exact word-fill
  controls. Do not borrow throughput, format, or GPU claims.
- [Linux's primary LZ4 decoder implementation](https://github.com/torvalds/linux/blob/master/lib/lz4/lz4_decompress.c).
  Its external-dictionary cases separate a match entirely inside
  the dictionary from one that crosses into output, including
  overlap. The transferable idea is the split, not unchecked or
  speculative stores. LR96 uses bounded Go slices and exact output.
- [LZ4 upstream headers and implementation](https://github.com/lz4/lz4/tree/dev/lib).
  Distinguishes contiguous prefix areas and separate external
  dictionaries. Treat optional independent history as an input
  representation, not a different compressed stream.
- [ZXC whitepaper (2026, author-reported)](https://libzxc.org/docs/whitepaper/).
  Reports throughput and compression together with the choice of
  parallelism and link speed. ZeroS3 measures 4/64 KiB and whole
  verified paths on the same records; no cross-project ratios.
- [Liu & Song, Improving LZ4 for Effective Compression and
  Efficient Query (PACMMOD 2026)](https://doi.org/10.1145/3786660).
  Bibliographic/abstract context only; the full text was not
  available from the DOI here. It motivates measuring actual
  dependency patterns but was not treated as full-text evidence.
