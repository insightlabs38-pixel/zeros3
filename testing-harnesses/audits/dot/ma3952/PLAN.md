# MA3952: standalone metadata verifier frame reuse
Reuse the verifier's existing 64 KiB frame on the tree walk rather
than allocating a new body for every checked read. No buffering,
changed bound, I/O count, verification skip or ordering change.
Test exact owned decoded rows and complete walk over one repeatedly
overwritten source frame with nested branches, plus stock real
checkpoint and portable snapshot, original producer, normal/race,
both Linux and exact inverse. MA3938 measured this arm separately.
