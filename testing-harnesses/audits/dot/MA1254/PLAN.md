# MA1254: price idle scan slab pools separately from active leases

MA1236 and MA1241 show lower active scan payload memory. They did not
measure size-class slabs surviving after a mix of bursts. Rebuild the
exact sizing choice in isolation with ordinary sync.Pool ownership,
the same 16 four-MiB lease charges, and phased, mixed, or short-only
burst sequences. Observe pre-GC, first GC (victim pool) and second
GC memory on the isolated process. No RSS or production memory
guarantee; background whole-system memory still requires a native
application workload if the isolated concern reproduces.
