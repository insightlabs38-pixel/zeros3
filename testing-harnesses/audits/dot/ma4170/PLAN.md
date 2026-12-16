# MA4170: resolve at most 16 raw-pack probes without a per-record prefix array

Keep the existing live-record filtering, digest verification, encoder, sample
ordering, deterministic PRNG, unique-payload budget, errors and reported
saving. Replace the cumulative array and map with fixed-size coordinate
and result arrays. Resolve sampled coordinates in logical order but run
the original visit order and summation order, preserving budget cuts and
ties. Direct test exact float bits and sampled bytes on real sealed and
open raw storage, plus irregular modeled table geometry; measure structural
allocations on large tiny-record tables, then stock repack regressions.
