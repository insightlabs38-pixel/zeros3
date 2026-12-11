# MA1267: qualify replay-body lifecycle before engine integration

Pending MA1264 cancellation bridge receipt. Test a transient
ordinary service response against the authenticated loopback origin,
preserving the normal retry factory, attempt timeout, outgoing length,
signed immutable proof, request counters and exact object readback.
Each retry must construct a fresh bounded cursor; close/drain of
one attempt cannot retire a different attempt's underlying source.

Price two distinct boundaries: caller cancellation should return
without waiting for arbitrary ReaderAt, but source ownership must
persist until all native reads finish. An optional request GetBody
factory has the same lease obligations as the initial attempt.
Keep receiver and client processes separate for allocation attribution.
Do not publish product changes while redirect/retry policy or a
permanently stalled source's resource limits are unresolved.
