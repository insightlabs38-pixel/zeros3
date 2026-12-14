# MA3085 · Reuse the root commit's speculative current/history map

The ordered commit batch holds two maps for a planned key: visible roots
and prepared history. Retain the already-created pending history pointer
beside the planned current pointer; that eliminates the secondary key
allocation and map without moving a history lookup after the commit.
The nil pending pointer is the exact original “no history prepared yet”
state, independent of a planned row with no current object.

Compare exact repeated PUT/DELETE/restore-order outcomes, conditional
rejections and same-key observations through a real durable transaction
group. Check concatenated ordered history, active roots and verified
bytes after reopening. Pair the fresh-insert negative control with wide distinct and repeated histories with
long scoped keys and explicit A/A. Measure method allocations and CPU
separately from signed request or storage-device claims.
