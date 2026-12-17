# MA4574: retained inventory path strings now own only their path

The actual Go distribution supplied 8,192 sorted paths, each with its
real size and content digest. For the 926,221-byte inventory, the
retained heap delta after GC was about 1.109 MB stock and 0.534 MB
candidate with the same kept paths. Parse allocations in ordinary
tests were 1.858 -> 1.772 MB per pass; CPU was not a clear win.
Ordinary and race checks retained every exact row, inventory digest
and size, and rejected the same noncanonical sizes. The data path
still validates sortedness and inventory SHA. This isolates path
ownership, not a full restore RSS claim. MA4588 is the separate
clean affected-subsystem qualification.
