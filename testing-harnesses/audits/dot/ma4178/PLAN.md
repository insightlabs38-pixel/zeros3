# MA4178: sparse Zstd mode heads with one-way exact dense fallback

MA4164 confirms the size benefit on short genuine frames, but dispatch-only
timings vary. On the already-qualified MA4160 ring/history policy, keep fully
keyed open-addressed heads only when complete decoded coverage is known,
≤384KiB, and the table is at most half the dense head bytes. Preserve the
original hash width, position ring, chain distance and emitted coding.
Bound sparse insertion work by a fixed probe cap, then migrate every occupied
head to dense exactly once before proceeding. Verify that normal and deliberately
forced low test caps leave historical predecessor matches intact on genuine
inert writer captures. Include long, concat/partial restart and no-model
controls. This is a prototype, not a stacked producer stamp or default patch.

The independent JS oracle `node ma4178/oracle.js` enumerates 131,072
abstract traces, 1,179,648 insertions and 63,853 sparse-to-dense switches.
Every previous head and each possible key remains equal to dense.
No recycled slots or tombstones: successful keys remain within the
fixed visited prefix. A failed insertion has not changed the table,
so its same position can be processed by the ordinary dense loop.
This does not replace genuine frame or restart checks.
