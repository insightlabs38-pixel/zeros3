# Research inputs

- [A Comparative Study of Compressed, Learned, and Traditional Indexing Methods for Integer Data (SEA 2025), full text](https://drops.dagstuhl.de/storage/00lipics/lipics-vol338-sea2025/html/LIPIcs.SEA.2025.5/LIPIcs.SEA.2025.5.html).
  Its index alternatives expose density and workload tradeoffs. Here the
  domain is only 10,000 and pointers remain in the authoritative hash map,
  so a general learned or compressed self-index is unnecessary.
- [Navarro, Practical Adaptive Dynamic Bitvectors (2025), publisher article](https://onlinelibrary.wiley.com/doi/10.1002/spe.3433).
  Adapting representation to update/query ratio motivates measuring the
  write path before retaining persistent bitmap state. This experiment
  instead builds a small temporary selection bitmap only for a request.
- [Pibiri and Kanda, Rank/Select Queries over Mutable Bitmaps (2021 preprint), full paper](https://pages.di.unipi.it/pibiri/papers/MutableBitmaps20.pdf).
  Word-level operations are a useful primitive for order selection. Ordered
  enumeration here only needs trailing-zero and clear-lowest-bit operations;
  a prefix-sum tree/SIMD rank structure is not needed.
- [RoaringBitmap maintainers, Go implementation](https://github.com/RoaringBitmap/roaring/blob/master/README.md).
  A plain bitset or compact array can be simpler than compression at small
  domain sizes. The 10,001 possible indices fit in 1,256 transient bytes.

- [S3 ListParts reference](https://docs.aws.amazon.com/AmazonS3/latest/API/API_ListParts.html). Continuation uses the last part marker of a truncated page; preserve exact cursor values.
