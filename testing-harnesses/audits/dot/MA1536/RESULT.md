# MA1536: wide offload planning using ordinal sort

In the extracted DF71/72 planner, sort compact integer ordinals
rather than copying wide candidate structs through the sort.
Apply the permutation in place once, then use the MA1530 slab.
Narrow tables reuse the same path. Equal sort keys use the original
row sorter; the test verifies identical tie order and row mutation.

All 120 grouping cases and the explicit duplicate-key control matched.
At 16,384 candidates this cuts a further 8–31% median sort/group wall
time versus the slab, with 131,072 extra allocated bytes per sort
and one allocation. The 64-candidate controls take the same path;
their timing varies, so the smallest apparent wins are not robust.
No live planner recommendation: the slab itself had just ~1.4%
best incremental whole-plan savings on MA1531's 192-pack holdout.
