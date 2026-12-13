# LR749: model bounded per-worker SHA state reuse

Use the actual official planner's member order. For each worker
(j modulo workers), compute how many states remain live and how many
fresh allocations a worker-local free list of 0/1/4/16 finished states
could avoid. In each worker's FIFO stream a state starts on the
first member reference and finishes on that member's last.
Check exact member coverage and no state left live at the end.
Reused and disjoint release-derived workloads are distinct controls.

This is a healthy hash-state allocation model, not finalized-digest
scratch reuse, whole-Verify memory, or a timing result. A native
candidate must release a state on both success and failure without
altering proof identities, reset contents or retaining extra bytes.

Result: all 160 worker/cap rows passed exact-feed convergence. At
eight workers one idle state per worker saves none for two or six
ordinary roots. For layout-derived disjoint shards, it reduces
576→8 allocations (curl) and 192→8 (CMake), independent of using the
compressed files or expanded tar feeds. Repeated curl aliases save
16 of 144 on compressed files and none on expanded tar. This is
especially relevant as a negative control for highly shared stores.
