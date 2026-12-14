# LR834 · Sorted-run fallback is not a clear export-planner win

[Do, Graefe and Naughton](https://arxiv.org/html/2010.00152)
reduce intermediate work by grouping during run generation
and using a wider final merge. ZeroS3 already requires a
digest-sorted final plan. We modeled one plausible variant:
sort/deduplicate bounded 8,192-row runs, then merge like-size
runs immediately. Compare with a 65,536-key early exact map
and exact sort after a late-cardinality handoff.

All 30 streams (131,072 rows; five distributions) produced
the same final sorted unique rows. The simple run merger had
peak modeled live rows of 262,144 on unique, 196,864 after
a late shift, and 49,152 for distant repeats. The bounded
map held 131,072, 131,072 and 16,384 combined logical keys
and rows, respectively. The latter counts each map key as
one item, not the same number of bytes as a row. The model
does not account for runtime allocator, comparisons within
run construction, actual Go memory, or external spilling.

Keep the flat sort and bounded map. A different in-place
merge or external scratch design could alter the result, but
the simple run strategy does not justify native validation.
