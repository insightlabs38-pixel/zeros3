# MA78: authenticated numeric session and model source adapters

Audit contiguous closed DF40 lines 112661–114297 (source/resolve contracts,
raw and reconstructed sources, session caches, directory and first body
bridge). MA75 already qualified window-position/gap geometry and LR46
qualified decoder tables. Keep those out of the primary experiment.

1. Reconstruct a real OLMo base and dependent with different numeric window
   geometries. Count stage-specific opens, verified base windows, bytes and
   allocations under serial and concurrent overlapping fan-in. Compare
   narrow and sustained ordinary workloads, including one-time work.
2. Investigate duplicate resolver, importance-vector, gap and window setup
   on cold overlap. Coalescing must not poison good waiters with another
   caller's canceled context, share state across unverifiable objects or
   introduce nested waiter cycles. Independently verify normal ranges and
   whole archives before favoring a candidate.
3. Examine row-permutation gathers, real authenticated packed extent
   work and serialization scratch; preserve exact row order and format.
   Compare packed source versus memory/ReaderAt to avoid mistaking a raw
   call-count win for reduced store I/O.
4. Publish only checked alternatives and honest negatives, never to the
   development or Duet branches.
