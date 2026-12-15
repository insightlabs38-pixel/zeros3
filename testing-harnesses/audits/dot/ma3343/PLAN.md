# MA3343: Carry the measured two-part prune improvement to DF103

MA3329 measured the streamed typed frame path plus the absent
mark-memo guard together in the durable prune, including
journal sync and real checkpoint publication. Recreate the
same two transforms from the pristine DF103 engine using
one new producer stamp. MA3336 verified the declarations match
the earlier owner, but that does not qualify a new binary.

Verify active memo eviction, original ordinary crash cuts,
mixed malformed later-frame replay, snapshots, unchanged frame
bytes and ordering, amended producer and both architectures.
Do not combine the pending sparse witness or prefix plan yet.
Timing belongs only to MA3329 until measured on this owner.
