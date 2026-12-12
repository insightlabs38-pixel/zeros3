# LR570 | Archive-wide shifts expose the fixed-grain cost

Repeat the *identical* LR568 native engine/test executable using a pinned ZIP's same member bytes in all three versions. Add an ordinary leading entry of different small lengths in the second and third versions, moving the subsequent entries and directory offsets. Input hashes and exact executable receipt are included. Each rebuilt ZIP validates and its existing members return the original bytes. All 432 signed ranges and pack checks pass.

With one old version retained, fixed 8 KiB and stock CDC allocated 3.596 MB vs 2.007 MB (+79%). Fixed 8 KiB ingested 5.39 MB, versus CDC's 2.22 MB, and still wrote 42% more in total even after charging CDC's 1.57 MB maintenance rewrites. On the other hand, the 18 narrow file reads totaled 0.148 MB vs 1.739 MB, at the same call count. Expiring every old version brings final space close again (1.798 vs 1.790 MB), not total writes.

Keep content-defined boundaries for archive histories that can shift. The read-grain win is real, but a verified separate proof index preserves this dedup advantage. This tests a controlled offset change, not a representative production distribution.
