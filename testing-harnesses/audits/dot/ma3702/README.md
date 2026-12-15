# MA3702: qualified LZRC prefetch frame roster

Clean DF106/107 change collects up to eight existing
cache-eligible frame ordinals before reading payloads.
Fewer than two skips speculative prefetch only; a needed
frame still reads and validates its original pieces in
the normal decoder. The multi-frame range/order and
fallback rules remain intact.

Each normal/race lane matched zero, one, two and one-
already-cached frame shapes, and exact signed whole plus
three ranged responses used authoritative serving (by
counters, no fallback). Five ordinary groups, four race
groups, producer attestation, both Linux builds and exact
forward/inverse patches passed. MA3676 is the independent
pricing receipt; it does not claim a device-I/O improvement.
