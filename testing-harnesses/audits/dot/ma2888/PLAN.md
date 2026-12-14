# MA2888 — Bound grouped-rewrite scratch without omitting integrity scans

DF91 grouped reclamation reads and checks each selected file in full,
then survivor slices can keep entire backing files alive until append.
Compare stock-shaped read/scan/retain against one bounded reuse
buffer and exact per-group survivor arenas. Keep the native full
frame scanner and all CRC checks. A surviving slice must never alias
the reusable read buffer. Use actual DF91 sealed files and a fixed
predicate at 1/10/40% retained frames, measuring bytes charged and
backing capacity separately.

This is a selected-frame extraction kernel using simulated winners,
not a report about actual compaction totals or p95. Full durable
reclamation would need an applied holdout with actual tombs, versions,
crash and reopen verification.
