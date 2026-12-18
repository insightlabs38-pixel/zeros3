# Persisted history in replication liveness and version listings

- Replication's retained-manifest liveness check scans namespace framing and compares the manifest ID (not the archived version ID) without constructing version entries. Current-root short circuit, mutable/frozen precedence, and the conservative error result are unchanged. If saved history is unreadable, it still counts as live.
- ListVersions directly sorts the fresh pointer slice returned by the disk decoder, retaining the original sort and the defensive copy for shared mutable or frozen rows. No persistent layout or authentication changes.

The same ext4-backed store was committed and reopened for every arm. With 2,048 archived versions, the simple liveness walker reduced oldest/latest/miss from 667–728 µs to 127–141 µs and 706.8 KB to 256 B, winning all three paired brackets on each query. Current-root was an unchanged control; timing varied at this scale. A wide full listing dropped 725.3→706.8 KB, with nearly identical median wall time; at 256 rows it used 90.9→88.6 KB and ran about 80→75 µs. These are measured allocations and warm internal calls, not storage or end-to-end throughput.

Two alternatives are preserved but not native: a packed manifest-ID scan improved liveness further, but some existing point lookups regressed in the same panel; reserving one pointer on the first write reduced allocation at 2,048 rows by about 24.6 KB but did not reliably beat both timing controls and made some overlay measurements worse.

- [Reproduction and experiment code](history-sibling-reproduction/README.md)
- [Literature and the next bounded-reuse falsifier](history-sibling-reproduction/literature.md)

28 ordinary and 28 race top-level tests passed, no skips. Signed v1/v3 responses and reopened fixtures matched the prior implementation; closure replication to the verified old peer, precise retention and CLI smoke passed. Linux amd64 and arm64, producer/source-map checks, and an independent byte-exact 19-part replay passed.
