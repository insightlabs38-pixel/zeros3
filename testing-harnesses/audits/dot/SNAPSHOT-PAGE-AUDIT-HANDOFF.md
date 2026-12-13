# Snapshot page memory handoff

Source: immutable integrated DF84/85 `1e8387833974f850320e4300b07b1a7cdcfc0d91`; never changed any protected ref.

- **Preferred isolated patch:** [MA2503](ma2503/df84-85-snapshot-stream-identity.patch), scanner validation computes the exact portable header/payload/CRC identity without allocating a second frame. Callers that return/export a portable frame keep the original behavior. Five focused tests and two races passed. [MA2500](ma2500/README.md) measured total allocation about 109 MB vs 137–142 MB on six actual surviving paged snapshots. No consistent wall-time claim.
- **Memory-focused alternative:** [MA2507](ma2507/df84-85-offline-snapshot-sweep-memory.patch) bundles the hash-only path with discarding validated descriptors during offline page sweep. Also five focused tests and two races. [MA2505](ma2505/README.md) kept the exact 334-live/169-removable set, with scanner boundary heap 19.81→6.57 MB, but whole timing was slower and total allocation not clearly better than hash-only alone. Use only if retained-memory pressure justifies it. Apply the bundle on its own, not on top of the isolated patch.

Both validate every root and preserve fail-closed behavior, the existing locks, portable hashes, snapshot format and physical deletion scope. None have been applied to the owner's integration branch.
