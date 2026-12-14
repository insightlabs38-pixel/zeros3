# MA3003 · Bound export planner state for heavily deduplicated snapshots

Full and delta export plans currently retain one 36-byte row
per occurrence until a global sort. Use a one-time sample on
large plans to select an exact map before flattening; stop map
tracking if unique cardinality reaches 65,536. Skip only
identical digest-and-length rows; contradictory lengths still
reach the canonical validator. Retain the real occurrence count,
validation of every manifest and existing digest order. Import
and inspect paths are not changed.

Compare planning and complete signed-independent bundle
roundtrips on archived and versioned input. Distinguish an
incremental allocation reduction from an export-throughput
win. Include mostly-unique and small controls plus a
phase-change test around the bounded-map handoff.
