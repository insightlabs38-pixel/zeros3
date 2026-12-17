# MA4856: mixed and late-sharing physical cold-catalog holdout

Build independent 2,048-row real paged snapshots. One roster shares its
early rows but not the tail; one has ten disjoint snapshots before
six closely related ones; keep a disjoint placebo. Fix canonical UUID
ordering so “late” is not an assumption. Clear decoded descriptor memos
before samples but do not claim a cold device. Validate body bytes and
fresh page verification counts, measure decodes and nominal cache
retention, local allocation, process CPU and wall.

The previous MA4850 patch remains a test-only experiment. Admit no
warm-resource regression or default from synthetic all-identical trees.
For a clean carry, require actual page verification before parse reuse,
bounded heap, and explicit changed/missing-page refusal and cross builds.
