# MA3231: Possible independently reusable J2 expiry patch

Do not start a clean stamp until the mixed foreground run and both
post-durability/cut suites finish. If supported, port bounded existing
abort-frame grouping only for J2 owner journals and nontrivial expiry
work. Keep J1 and small sets serial, retain the pass cap, exact
candidate recheck, correct cancellation boundaries, and released
reader lock during sync. Do not introduce a new setting or on-disk
record. This would be an audit-branch alternative, not a deployment.

Compare exact applied IDs and signed foreground receipts with no added
latency, and a clearly labeled paced barrier case. Include surviving
unrelated sessions, sync count, J2 logical bytes, current cancellation
behavior, failure/rollback, acknowledged counts versus durable replay,
both Linux builds and exact inverse. Keep the quiet negative memo,
detached roster and point-proof changes out of this patch.
