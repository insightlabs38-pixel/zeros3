# Primary sources and transfer

- [Ferragina, Rotundo and Vinciguerra, Two-level massive string dictionaries (2025), full paper](https://www.iris.sssup.it/retrieve/edebb23f-7d04-4229-ac6f-65f9c7a0b8fc/Two-level%20massive%20string%20dictionaries.pdf),
  §3.2 and §4.1. Front/rear-coded blocks and compressed prefix-aware probes
  avoid comparing bytes known equal. Here the shared prefix is already
  available in the record; no trie or representation change is needed.
- [Varki and Boucher, Accelerating String Comparison in RLZ Compressed Sequences via LCE Jumps (2026)](https://doi.org/10.64898/2026.06.11.731742).
  The indexed author manuscript describes skipping provably equal segments
  before lexicographic comparison. Direct full-text open was challenged/blocked;
  this campaign uses only the accessible description, not its quantitative
  claims. RLZ's general matching index is unnecessary for a direct predecessor.
- [Lasch et al., Faster & strong: string dictionary compression (2020), full text](https://link.springer.com/article/10.1007/s00778-020-00620-x).
  §2 gives practical restart group decoding and the traversal/size tradeoff.
  Vectorized grammar decoding is not being tested in the native V4 format.
- [RocksDB block iterator, primary implementation](https://github.com/facebook/rocksdb/blob/main/table/block_based/block.cc).
  `ParseNextKey` bounds shared bytes and replaces the suffix. The local
  experiment tests an order proof before that replacement; ordinary iterator
  reconstruction alone does not certify whole-page order.
