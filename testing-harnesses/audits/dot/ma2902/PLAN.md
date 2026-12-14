# MA2902 — Choose a large-run buffer only after real ext4 cold evidence

MA2883's warm tmpfs comparison favored a 256 KiB borrowed reader
for allocation, with 14 section reads versus five at one MiB.
Measure that narrowed candidate and the unchanged one MiB reader
on the qualified combined DF91 patch, with the natural default
million-row corpus explicitly on ext4. Verify warm and advised
sample residency and measure actual section reads, full reopen,
and exact signed ranges/pack bytes. Keep 64/16 KiB tuning out
unless the stronger conservative candidate survives cold costs.
