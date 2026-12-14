# LR866 — matched-size wider boundaries on structured snapshot history

[WideCDC (FAST 2027 prepublication), table 1](https://www.usenix.org/system/files/conference/fast27/fast27spring_prepub-udayashankar.pdf)
includes Redis benchmark snapshots, distinct from the release tars tested
by LR861. Test transfer to a bounded *different* database-engine workload:
real release tree revisions stored through SQLite, with independently
verified rows. Use the same natural edits for incremental on-disk snapshots
and for separately compacted VACUUM snapshots. This is not a recreation of
the Redis, map, or SIMD evaluations and cannot refute them.

Select a fixed roster from each first verified release without reading
the later geometry. All later content uses real source member bytes.
Train each width only on the first incremental curl SQLite prefix; freeze
before replaying five later curl and three libarchive snapshots of both
layouts. Apply the same measured mean-size ±10% gate, retain real chunk
counters and extend the metadata charge sensitivity. No branch code or
block packing change. Assert database integrity and exact row bytes at
every version, publish only scripts and hashes, not database contents.
