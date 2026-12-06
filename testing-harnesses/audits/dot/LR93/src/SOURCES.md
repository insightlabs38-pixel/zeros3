# LR93 primary source notes

- [Liao, Petri, Moffat and Wirth, WWW 2016: Effective Construction of
  Relative Lempel-Ziv Dictionaries](https://doi.org/10.1145/2872427.2883042).
  [Author manuscript](https://people.eng.unimelb.edu.au/ammoffat/abstracts/lpmw16www.pdf).
  COVER greedily covers frequent substrings instead of initially fixing a
  sampled basis then pruning. Keep the current score and greedy order as
  the exact control. A change to the internal representation is different
  from changing what counts as coverage.
- [Zstandard reference fastCover source](https://github.com/facebook/zstd/blob/dev/lib/dictBuilder/fastcover.c)
  and [training documentation](https://github.com/meta/zstd/blob/dev/programs/zstd.1.md).
  The frequency table width and training sample budget are tunable. The
  reference also separates training and scoring, caps huge samples, and
  supports acceleration. Test positional and content-hash subsampling
  separately. ZeroS3 counts records, rather than giving repeated
  occurrences within one record equal full weight. No Zstandard bytes or
  code are embedded.
- [Efficient Large-Scale Text Precompression via Approximate LZ77
  Parsings, SEA 2026](https://doi.org/10.4230/LIPIcs.SEA.2026.16).
  Their prefix-free parsing uses sparse anchors and exact checks where
  needed, on substantially larger repetitive streams. This motivates
  content-selected d-mers as a separate arm from positional stride.
  Neither arm is a reproduction of their parser.
- [Chehaidar et al., OptFSST, ADMS/VLDB 2026](https://vldb.org/2026/Workshops/VLDB-Workshops-2026/ADMS/ADMS26_4.pdf).
  Their static symbol table keeps independent decoding. The short-string
  example in Section 5 makes serialized-table overhead visible. Count
  both of ZeroS3's dictionary copies in actual verified held-out packs;
  do not infer a useful dictionary from trial-code totals alone.
- [Optimizing sparse and skew hashing: faster k-mer dictionaries (2026)](https://pmc.ncbi.nlm.nih.gov/articles/PMC13340181/).
  Most accesses in their sequence-index data need not share one expensive
  representation. Compact common cases, retain exact overflow, and
  test a simple sparse-map control against higher occupancy. Their input,
  membership contract, and reported speedups are not ZeroS3's.
- [Dinklage, Fischer and Prezza, SEA 2024](https://doi.org/10.4230/LIPIcs.SEA.2024.9).
  The bounded top-k trie uses approximate frequency to find repeats beyond
  local windows. Restrict LR93 to candidate filtering rather than
  importing a different compressor. A future trainer could prioritize
  cross-record heavy hitters, but must preserve exact final packing.
