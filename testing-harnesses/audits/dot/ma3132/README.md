# MA3132 · Bind only reported packs for physical repair

Scrub repair needs only inventoried packs named by the bounded report.
The experimental lookup keys those repair targets first, then scans
the same inventory and binds just those paths. It keeps enumeration,
stub registration, unresolved diagnostics, repair checks and bytes
unchanged. It does not filter what scrub scans.

Eight mixed-tier roster controls matched in normal and race runs,
including absent IDs, repeated digest names across tiers, and empty
record groups. At 32,768 entries and 256 matched targets, the binding
kernel used 32,912→7 allocations. This is an in-memory roster result,
not end-to-end repair time, I/O reduction or process RSS. The native
signed repair, repair publication cut, recode and scrub resume also
passed in both phases.

MA3141 separately qualifies the standalone clean patch and records
allocated bytes. The current recipe remains an experimental overlay.
