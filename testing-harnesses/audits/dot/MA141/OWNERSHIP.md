# Candidate-array ownership and refined cutoff

The current three planner callers are compactLive, carryLivePacksOnce and tierRebalance. Each orders or filters candidate rows before planning, then reads and consumes the full batch plan in one operation. Builders copy the raw/encoded bytes they need and never store a candidate row view. Carry's custom order runs before plan construction and the later proof list receives value copies. Codec and context selection in the staging path only read input batches. Clipped capacities prevent append operations on one batch from writing into the next. No caller caches an individual batch.

The isolated short-lived partial-view counterexample is real (65.5 KB owned vs 12.58 MB borrowed for one retained group, while complete retained plan is 19.51 vs 12.59 MB), so a new caller that stores a batch independently must clone it. Do not generalize borrowed arrays to arbitrary return APIs.

At 75% retained carry, retaining the entire old input used 12.58 MB after GC versus 10.53 MB for the baseline. The refined candidate allocates exactly the partial carry count at every intermediate fraction (9.44 MB for that same 75%) and borrows the existing candidate array only if every row is needed. Native exact partition planning and bench checks are separately preserved. The earlier 75%-borrow patch remains an explicitly unselected alternative.
