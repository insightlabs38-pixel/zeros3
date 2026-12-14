# MA3158 — bounded grouped input through the full pack verifier

A test-only input adapter feeds actual signed bundle bytes through the same
pack validation, not a cached or simplified proof. It checks the entire
sidecar witness at each open and preserves original header/index reads.
A stale witness falls back to fresh ordinary I/O; a damaged owned input
buffer is refused by the existing validator. Reopen reads remain exact.

Each focus and race phase matched 18 complete member proofs. Dense readout
keeps the 12→7 origin GET reduction with 5,652 extra bytes over 13.03 MB
and one reused 4 MiB backing buffer. Sparse remains six GETs, equal bytes
and no grouping allocation. This does not yet compare against the whole
multi-worker scrub's elapsed time: MA3165 uses equal worker slots and a
controlled-delay signed endpoint plus an identical-code control. No
production cursor, format, cache admission or background policy changes.
