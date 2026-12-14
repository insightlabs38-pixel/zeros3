# MA3094 · Existing compact root codecs in a J2 shadow fixture

A test-only writer switch selected the already present compact codecs;
no encoding or default changed. Both exact signed DELETE result pairs
matched. All 192 archived bodies per run, the current objects, and a
subsequent ordinary JSON group survived verified reopen.

Long-key bulk DELETE journal bytes were 98,599→46,016; ext4 allocation
increment was 98,304→45,056 bytes. The shorter key range used
79,974→27,392 journal bytes and 81,920→28,672 allocated bytes.
These are the exact fixture's new journal bytes, not whole-store space.

Current J2 replay accepted old JSON, the fenced compact groups and
subsequent JSON. Older reader/rollback compatibility and actual
server overhead are not settled. No default or production patch.
