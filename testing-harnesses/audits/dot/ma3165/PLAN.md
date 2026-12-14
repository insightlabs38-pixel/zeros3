# MA3165 — compare grouped remote verification under equal concurrency

MA3147 isolates signed range transport and MA3158 feeds it through full
member validation. Neither settles whether fewer GETs win against the
real multi-worker scrub. Compare healthy whole scrub with the same
pack set, signed local endpoint, bounded worker count and proof for each
member. Test zero injected delay and a fixed 25 ms RTT per origin GET,
one and two workers, and an independent same-code A/A control. This is
a loopback replay, not production WAN, provider economics or a default.

Use a lazy 4 MiB buffer per verifying worker, at most 8 MiB total here.
Local and singleton packs still use their usual proof. Preserve every
index, declared pack, record validation and body digest; whole membership
and reported counts must match; run transport failure and corruption
controls separately (MA3158). Publish a measured behavioral difference
only where it separates from A/A. No cursor, policy, client or server
changes are included.

Gate for a replay-only recommendation: in the 25 ms arm, at least four
of five paired candidate runs faster with median wall ≤0.85× while the
same-code control is >0.90×. Treat low-delay or high-concurrency loss as
a tradeoff rather than a universal policy recommendation. Under either
result, keep existing production behavior until separately coupled to
its real cursor, lock, failover and foreground-load constraints.
