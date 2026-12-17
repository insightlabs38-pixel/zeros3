# MA4898: stop retaining chunk lists for unchanged replication windows

The native planner appends full source descriptors to w.skipped, but
the consume step reads only count, logical bytes, and total chunk
references. A plan may wait behind the previous window's transfer,
retaining an entire unused chunk roster in the meantime. Test an
aggregate summary after the old validation + identity check. Keep
both fully verified descriptions until the existing decision; do not
change wire fields, omission policy, old peer handling or equivalence.

Use two independently signed real stores with wide identical objects
and exact version/accounting checks; measure live bytes after GC while
the completed plan is deliberately still retained. Compare two
duplicate controls. Separately check mixed unchanged/changed planning
without publishing it. Focus/race with frozen owner and fixtures.
