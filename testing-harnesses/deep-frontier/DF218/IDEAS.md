# DF218 ideas beyond the mission

- **Which models saw this sample.** Sample IDs are content digests and pages are content-defined, so membership of many corpora (and of the generations each training run pinned) could be indexed by ID across a store:
  "every run that read sample X", takedown of one sample across all corpora as new generations, and proofs of absence. Needs a store-wide reverse index, which no part of the store keeps now.
- **Decoded caches by plan.** Seneca (FAST '26) caches decoded and augmented samples and substitutes cached ones within an epoch. A plan is a pure function of root, seed and epoch, so a server could prefetch and keep
  the decoded form of the next window for every rank, and substitution could be recorded as a plan of its own that remains reproducible. Needs decoders in the engine, which it has not.
- **Index a replaced shard by what it shares.** A replaced tar is indexed anew in full (`bytes_indexed`). The store already knows which chunks of the new object it had; members whose bytes lie in unchanged chunks at a known
  shift could take their records from the base. Worth it for corpora that are rewritten shard by shard with small edits; not for the usual append-only shards.
- **Packing in plan order.** For random access by a global shuffle, a generation could carry a second, physical layout (packs ordered by a common epoch-0 permutation) so a whole epoch is sequential reads, while membership and
  IDs stay the same root.
