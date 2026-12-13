# MA2579: qualify narrower member IDs for long dense history proofs

LR754 found that field width, unlike run-length encoding, helps
fully interleaved aliases. Keep reuse planning, reads, hash
assignment and physical order unchanged; directly write 8-bit
member IDs at no more than 256 roots, 16-bit at no more than
65,536 roots, only for long schedules. Do not allocate the
full-width buffer in these cases. Both other columns are left
alone. Read ID order and actual cached bytes must remain exact.

Qualify on actual connected/many-alias objects, with identity and
fallback controls. Preserve the ability to inspect full-width
plans in existing tests and do not claim the modeled LR754
three-column savings for this one-column candidate.

The 256-root native alias case used 8-bit IDs for 14,848
events and reduced planner allocation 289,752→240,600 B
with similar median time. The 384-root, 22,272-event case
used 16-bit IDs and reduced 397,784→356,824 B, but was
slower (2.22 vs 1.95/1.99 ms) in this small paired sample.
The 464-event small control was unchanged. The candidate
expanded to exactly the old plan and hashed native objects
correctly. Keep the 16-bit path optional; not a blanket speedup.

All four focused groups and two race groups passed, including
the existing logical and late-physical-damage controls. The patch
is relative to MA2571, not an official engine branch update.
