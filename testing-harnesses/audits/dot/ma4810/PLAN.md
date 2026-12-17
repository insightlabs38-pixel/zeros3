# MA4810: guarded restore preparation slab, independent stamp

Compose from the immutable DF123/124 owner through the tested
ring and record-reuse trial, not by stacking producer stamps.
Allocate the bounded records only when the workload wraps the
whole window, keep small restores on ring-only, and keep each
notification fresh. No change to scheduled requests, completion
ordering or transport. Validate current legacy/paged and same
store/remote signed restore checks, conflict, deletion and
witness controls; ordinary/race, focused retire-all, dual
Linux and exact inverse. Any isolated setup allocation gain is
not a whole-process or latency result.
