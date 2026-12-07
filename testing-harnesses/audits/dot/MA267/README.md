# MA267: prevent old compiled XD programs from repopulating a purged cache

**EFFECTIVE internal cache contract.** The manifest cache's old-flight race did not carry over uniformly. The chunk cache already refuses stale inserts under its write lock, and replay-tier IDs include an epoch. The compiled XD program cache had neither guard: purge cleared bodies and admission history, but an older decoder could repopulate the cache when it returned, and later readers could join its flight.

Tag each compile flight with the existing cache instance's monotone purge generation. A post-purge lookup ignores an earlier flight; a completing flight only deletes its identical slot. Eligibility is checked again at admission, so it cannot repopulate the new epoch or clear its ghost entry. A caller already using immutable compiled bytes may still finish. Standard second-sighting, range scan admission, fallback when a leader errors, SHA, and decoding remain unchanged.

Channel-controlled tests separately cover late repopulation, first sighting after purge, old/new completion orders, and new-result retention. Baseline directly repopulates the purged cache in the stubbed callback control; candidate passes 20 repeated race runs of extracted definitions. The full affected source passed DF42 admission, flight, primed and residual frames, windowed reads, and independent Verify behavior; DF45 identity remains unchanged.

This is a serving-cache freshness and resource-boundary fix, not an input-exploitation or observed production-corruption claim. It leaves the independent caches' contracts unchanged.
