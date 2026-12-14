# MA3285: Bound detached arena growth without retaining sessions

MA3278 detached copies are much cheaper for sparse uploads, but
65k populated sessions still used 6.7% more allocated bytes than
the compact control despite far fewer individual allocations.
Separately test two passes under the same snapshot lock: count
the nonempty roots and their part slots, then allocate both arena
slices exactly once. Measure the cost of a second map walk against
growth. No remembered density, persistent counts, or speculative
capacity. Keep the trial separate because extra work inside mu
can hurt writers even when allocations fall.

Use all-empty, sparse and dense exact signed/model controls
from MA3278, including observed part order and malformed diagnostic
identity. Bench the compact incumbent, one-pass arena, exact-size
arena and duplicate one-pass, report memory and CPU independently.
If it pays, test actual writer contention before selecting it.
