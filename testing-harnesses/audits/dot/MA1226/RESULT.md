# MA1226: qualified raw and compressed read-index build portfolio

Composes qualified MA1215 direct output with MA1222 maximum raw
scratch from exact DF69/70. Keeps identity, block parsing, stored
bytes, signed reads, decoder, residency and charging unchanged.

The stock comparator emitted identical bytes for both remote
alignments and all native modes. Raw curl/Pingora/SQLite cumulatively
allocated about 48% less; DEFLATE and LZRC saved about 17%/20%.
These are complementary paths, not additive process-wide gains.
CPU ranges crossed parity; no throughput claim.

Six normal/race groups passed, including 56 exact signed ranges
per run, raw/DEFLATE/LZRC spans, ordinary offload/recall
and producer checks. Linux amd64/arm64 built; ARM wasn't executed.
The full patch and MA1215 add-on both reapply without fuzz to the
exact tested source. Both independent predecessors remain available.
