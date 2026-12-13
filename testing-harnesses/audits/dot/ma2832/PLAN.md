# MA2832: skip the inventory scan when no retirement can be hidden

The reload-side `retireSet.hide` currently scans every reopened pack
even if its retirement map is empty. Compare an under-lock empty-map
check and a bounded small-map scan for any already-swapped member.
Require unchanged old/new ordinal visibility and identical snapshot
reuse. Test empty, pending-but-not-swapped and truly mixed states.
This is an under-lock kernel diagnostic. It does not price full reload,
opens, persistence, network, or the separate MA2831 swap guard.
