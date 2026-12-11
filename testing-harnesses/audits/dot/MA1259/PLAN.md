# MA1259: bound idle slab capacity without conflating it with active charge

Compare the incumbent and MA1236 sync.Pool policies against explicit
bounded idle reuse (24 or 48 MiB across all four classes). Do not force
another GC during the workload. Measure retained heap after one/two
GCs, total allocations, and exact retained bytes held by the explicit
pool. Preserve active lease count and selector from MA1254. The
explicit free list stays rooted when idle; that persistence is a cost,
not a leak or evidence it belongs in the product. No engine change.
