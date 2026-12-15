# MA3369: avoid repeatedly trying expensive age certificates

MA3367's age proof saves allocations when no version is old,
but repeats nearly all decoding if the first expired version
is at the end. Test a per-plan circuit breaker: after three
expensive late misses, skip 16 rows, then sample again. A
successful or cheap proof re-enables attempts. The plan still
uses full incumbent decoding when a proof is skipped or fails.

Compare incumbent, eager proof and adaptive proof in the same
fresh published namespaces. Include all-young, first/last old,
clustered mixed, interleaved mixed and an old-to-young
transition. Compare probes, allocations, elapsed time and
full plan parity. No global adaptive state or format change.
