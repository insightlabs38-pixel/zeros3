# Namespace discovery: detach ListBuckets sorting from Store.mu
ListBuckets already copies immutable names and timestamps, but it
keeps Store.mu through a comparison sort of the detached values.
Test unlocking before the same reflective sort, then separately add
a typed comparison. Concurrent HEAD timing and direct lock occupancy
are priced at 64, 4,096 and 16,384 prepopulated roster entries (the
scale panels isolate listing; do not simulate durable bucket creation).
A separate signed test uses real durable edits, stable timestamps and
restart, requiring identical complete XML in all three modes.
This is a lock-duration experiment, not a claim about ordinary bucket
counts or tail latency on all multitenant workloads.
