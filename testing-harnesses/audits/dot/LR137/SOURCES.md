# LR137 primary full text
- [Raman et al., PVLDB 2026, Demonstrating Indexing for Near-Sorted Data](https://www.vldb.org/pvldb/vol19/p4694-raman.pdf),
  4 pp., SHA-256 66183ef10ce7ee4354ab7c19b7a2e31fb3200a63382f8a4bfe55222b5eb54e02.
  Compares a tail leaf fast path with approaches designed for out-of-order
  keys. Test near-sequential append apart from near-front insertion and
  broad scatter rather than interpreting append as a general workload.
- [Mei et al., PVLDB 2025, Disaggregated State Management in Apache Flink 2.0](https://www.vldb.org/pvldb/vol18/p4846-mei.pdf),
  14 pp., SHA-256 7877cdfad061a9715e3a671612b08000cca546df3b74febe795f1a066cbb0ee7.
  §§3.2–3.4 discuss periodic snapshot I/O and shared persistent state.
  Distinguish same-node latest-state cost from bytes retained across
  several immutable versions. We do not build a distributed backend.
- [Auvolat and Taïani, SRDS 2019, Merkle Search Trees](https://g-trees.github.io/g_trees/assets/references/auvolat2019merkle.pdf),
  11 pp. including front matter, SHA-256 822672a6caccf52ec6d9697016cc0daa2148861ea8756160cdf8fa179c5e4222.
  Ordered digest-addressed nodes make version comparisons local.
  We measure ZeroS3's existing boundary algorithm, not the authored MST.
- [Accelerating Prolly Trees, DLT 2024 author paper](https://dlt2024.di.unito.it/wp-content/uploads/2024/05/DLT2024_paper_34.pdf),
  full 18-page text readable through the web tool; direct download not
  retained. §§3.3–3.4 treat boundary placement and a rightmost anchor path
  separately. Sizes and timing are not comparable to the current archive.
- [Dolt's storage implementation](https://www.dolthub.com/docs/architecture/storage-engine/prolly-tree/)
  and [2026 mutation visualizer](https://www.dolthub.com/blog/2026-08-10-prolly-tree-visualizer/)
  independently document matching content-addressable nodes across updates,
  nonzero tree path cost, and physical chunking decisions. The packed
  preview is an analogous storage accounting probe, not a Dolt port.
