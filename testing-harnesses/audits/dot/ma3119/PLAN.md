# MA3119 · Count fully protected persisted histories without materializing them

When `keep-last` already covers a persisted row's entire version count,
no archived object can be selected. Today the planner still decodes
every entry and then clears the selection. After MA3113, measure using
the checked root-only traversal to validate all fields and count these
rows without allocating full versions. Keep ordinary selection for
mixed or eligible rows and allow no corruption to be masked by the
count fast path. Do not scan beyond the requested key/prefix.

Demand exact report order, empty/nonempty slices, counters, corruption
status, and exact removal IDs against the owner, including irregular
sequence and archive times. Compare no-op, mixed and fully selected
retention in a real consolidated test namespace of generated histories. This is a planner
optimization only; no change to apply, data retention policy, or the
journal.
