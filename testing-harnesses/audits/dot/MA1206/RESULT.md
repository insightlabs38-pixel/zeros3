# MA1206: post-write bound is not itself an admission policy

Stock and true post-write overflow produced the same outcomes across
both families and caps when tested **without** a spare-slot split.
Both still evicted all 12 peers in the active-scan lanes. This rules
out the semantic change by itself as a solution to oversized scans.

With the same original split, checking actual used bytes rather than
reserving a next slot after each write removed all 12 active-scan
evictions. Returns to the warm peer and same-archive prefix stayed at
zero GETs. Pingora tail remained at zero, while curl tail fetched 55,112
bytes across two passes per cap, versus zero for original split but
972,616 bytes with stock. This matches serial MA1196's conclusion
without changing the pre-write reservation check.

All 3,504 signed replies and final deep checks passed. The 90% eviction
target, filesystem pressure fallback and layout remained unchanged.
This is an independent experiment, not a production semantic change:
the snapshot split still has the MA1198 concurrency caveat, and the
extra benefit does not address held-out interior request costs.
