# MA2210: Test the one-page cross-stub bridge on release histories

Pinned nginx and zstd releases (all four per family), stored as their uncompressed tar streams, normal versioned key history. The experiment allows longer bundle members locally so both real origins include a two-stub bundle. Exact signed latest whole, wide, and 4 KiB responses under a clean remote page cache; compare stock versus a one-page cross-stub bridge at 0 and a fixed extra 8 ms per GET.

All 120 timed responses matched; in 60/60 paired comparisons **GET count and origin bytes were identical**. Both whole-read histories joined one additional stub in the planner, but no physical GET was consolidated. With 8 ms added, paired whole wall ratio was 0.970 for nginx and 1.064 for zstd with identical network work. Wide and short did not join any stubs. Do not select a default: MA2208's benefit is geometry-sensitive and did not transfer to these release histories.
