# MA2891 — Durable ext4 seal append after writer reservation

MA2886 fused group-seal construction avoids intermediate payload and
trailer reallocation. Test against the already qualified MA2889
reserved writer in the actual agSeal/agWrite path. Restore an exact
pre-seal native prefix for each arm outside the timer, then charge
native lock/update, frame serialization, write and sync. The whole
finished file must match the genuinely sealed ext4 file.

Same native group files as MA2885, seven reversed pairs. This is an
actual seal append cost, not per-object Put or mixed workload p99.
The fused candidate stays diagnostic until full native evidence.
