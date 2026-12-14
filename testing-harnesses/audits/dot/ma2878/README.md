# MA2878 — Pack ID slabs cut allocation count, not retained string bytes

The first harness was accidentally wired to prior decoder arms.
Discarded those timings and corrected both timed and exactness
calls to the actual slab decoder. The final run compared true
8/32/128-ID slabs to the existing borrowed decoder; IDs and
all typed metadata matched exactly.

At default million-row metadata scale, 8-ID slabs eliminated
93.4% of allocations in this specific run-open phase but saved
only 4.0% allocated bytes. CPU changes were mixed at the margin
and the 128-ID arm did not help. If only one ID per slab remains
referenced, it can pin 8× the stock bytes even in the 8-ID arm.
No adoption without a real survivor-ownership holdout.
