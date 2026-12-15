# Clean wide-roster-only unlock before sorting
Use the unchanged reflective comparison. Guard at 2,048 copied
entries: the fixed-work trials showed consistent HEAD and PUT tail
benefit at 2,048 and 4,096, but did not justify moving small/1,024
roster work. A detached complete copy is the read linearization
point; no new roster cache or mutation counters.

Qualify exact signed rosters immediately below and at the guard,
then 24 in-flight reads while a same-name bucket is durably
deleted/created with a stable timestamp. Only byte-exact captures
of the two legitimate states are accepted, plus durable return
below the guard on reopen. Keep the XML allocation patch separate.
