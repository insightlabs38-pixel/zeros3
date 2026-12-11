# MA1585: standalone journal hash-scratch patch for DF73/74

Base commit `6a060cad098a2347326645d02fff33bf072a0d93`;
engine blob `e3eadf8b8ed222f4d2b3266d65b42f0be0ab11c5`.
[Apply this patch](journal-prefix-scratch-df7374.patch) to that base.
Eliminate work when hashes cover the entire prefix. When just one
block needs hashing, avoid spawning a worker and allocate scratch
only for its unread bytes. Keep parallel behavior for larger work.
Does not replace any digest, read, seal, or frame check and does not
alter stored format, the cursor, or the default block size.

[MA1583](../MA1583/RESULT.md) measured 79% fewer allocation bytes on
fresh cursors, 15% fewer with a checkpoint, and 30–31% fewer for
sealed + append. The isolated multi-worker control was unchanged.
This qualification compares 63 aligned/unaligned and reuse
cases against the previous implementation and matches nine complete
cursor results over real fresh/checkpointed/sealed histories.
Normal and race pass, and both Linux architectures build. Exact
zero-fuzz application and producer stamp, existing producer
checksums unchanged. This artifact excludes two-proof fusion.
