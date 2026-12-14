# MA2911 · Sealed typed-scratch patch for mostly stale grouped reclaim

One native frame scanner now optionally reuses a caller-owned
typed slice. Only the existing bounded MA2899 compaction branch
supplies it, retaining at most 65,536 rows between victims.
Ordinary scans and the large/non-eligible fallback still pass
nil. Survivor bytes, CRCs, damage decisions, sync and format
are unchanged.

[MA2907](../ma2907/README.md) measured 34.41→27.41 MB
allocation (20.3%, all seven pairs) beyond sealed raw scratch.
Whole-reclaim timing was more variable. This clean version
passed eight normal and eight race groups, fresh 24,000-record
ext4 compaction, the same three reclaimed groups and exact byte
oracle, 48 signed survivor reads each, producer identity, and
both Linux builds.

Apply the full patch to closed DF91 or the incremental patch
to exact MA2899, not both. Reproduce via `bash ma2911/run.sh`.
