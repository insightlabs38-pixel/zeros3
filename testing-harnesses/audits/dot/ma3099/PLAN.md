# MA3099 · Release completed root descriptors after a real queue cut

MA3093 proved the Go backing-array effect. Compare the actual queue on
the exact DF94 source: keep an initial leader blocked while two more
requests enqueue; use the existing transaction cut to leave a suffix.
Once the completed prefix caller has returned, keep the next leader
working and test whether the old descriptor is still reachable. Check
that the suffix resolves exactly once and normal writes still work.

Clear the consumed prefix only when the suffix shares the backing
array. Leave completion signaling, error handling, and handoff in
their existing order. This is a reachability test, not an RSS claim.
