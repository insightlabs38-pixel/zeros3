# MA3540: grouped expiry retains whole-GC storage outcomes
Run actual online maintenance with GC twice, on 130 expired
multipart sessions containing real loose parts plus four
protected uploads. The first pass removes the capped 128,
the second two. Stock and grouped widths did the same work in
v1/J2 normal and race: all 128 distinct unshared chunks absent
from CAS after the passes, three retained distinct chunk IDs
through all four protected uploads and exact contents on reopen.
No special case for the old uploads sharing a protected chunk.

The one ordinary fast-local pair per journal format took
3.84 -> 6.15 ms (v1) and 3.30 -> 3.72 ms (J2) for the two
passes. Race time moved the other way. This supports matching
reclamation and retained bytes, not a general fast-storage
latency win. Loose data only; do not extrapolate to pack or
remote space, and keep the confirmed barrier reduction separate.
