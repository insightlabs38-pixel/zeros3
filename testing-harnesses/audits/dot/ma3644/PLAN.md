# Clean projected checkpoint history planning
Move only whole/prefix prune planning to the exact pinned
merged history view already tested in MA3630. Disk rows
retain full structural validation while selected receipt
fields only are materialized; overlay and unordered
fallbacks use the original picker. Single-key plans stay
unchanged. Test a real larger checkpoint and reserved
overlay, exact read-only plan against the old materialized
oracle, native pruning and reopen, race and both builds.
No persistence/retention or journal semantics change.
