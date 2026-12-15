# Select history prune without copying protected versions
The only current caller reads returned selected pointers
from an already captured history snapshot. If sequence order
is valid, a capped read-only prefix can cover keep-last
selection and monotonic cutoff. For out-of-order dates,
allocate only exact selected pointers; do not assume wall
clock order. Unsorted sequence falls back unchanged.
Price monotonic, sparse, dense-crossed, clock-rollback and
unordered physical histories, compare exact plan and reopen.
No change to deletion, frame ordering, disk layout or cutoffs.
