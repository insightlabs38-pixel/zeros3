# Qualification

- Exact model: seeded 100,000-op identity, eviction and byte-budget parity across array/MRU/linked; probes include a single over-budget resident.
- Real sidecar grid: all 972 warm timing cells complete; 18 concurrent-install runs and 18/18 install/eviction fixture passes.
- Native: 16 passes (eight test functions × two), including raw, restartable DEFLATE, LZRC, disk-cache restart, read-index parsing and authenticated proof.
- Race detector: 15 passes (five × three); exact concurrent cache install, LRU, DEFLATE, LZRC and upper-tail proof.
- Package vet and no-dependency standalone build succeeded; selected source reapplied cleanly and matched the exact SHA.
- No full repository suite or WAN benchmark; no upstream application.
