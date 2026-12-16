# MA4248: stop copying verified chunks that cannot be admitted

A shard with 65,536 bytes can store a 65,408-byte payload plus
its 128-byte entry charge. At 65,409 the store cannot admit it.
Previously each repeated candidate still copied the full data.
Across 256 repeated 262,144-byte offers, allocation drops from
~67.1 MB to zero; at one byte over cap it drops ~16.8 MB to zero.
Just below and at cap, allocation, hits, ownership, and cache
contents are unchanged.

The narrow guard runs after the existing door, throttle and
retirement checks, preserving stale-drop accounting. Both signed
loose and sealed stores serve identical 92,549-byte real chunks
under a 64 KiB shard budget, without admitting them. Existing
cache-bound, adaptation and integrity controls pass ordinary and
race. Both Linux builds and exact reverse pass. The initial
test-fixture signature error is retained; no successful tests were
repeated. This is an allocation fix, not a disk or latency result.
[MA4262](../ma4262/PLAN.md) separately tests whether impossible
admission should avoid repeat-to-whole promotion.
