# MA3432: exact bounded candidate ranking in the optimizer
Separate LR921's question about ranking policy from ranking overhead.
For a small candidate budget, retain the exact best scores and right
processing-index tie-break without allocating and sorting all scored
objects. Same-key votes, similarity-run lookup, candidate fences and
trial budget remain unchanged. Price sparse/wide and tie-heavy cases
plus existing real similarity/plan paths, including fallback. No
change in candidate policy, pin price, output format or retained data.
