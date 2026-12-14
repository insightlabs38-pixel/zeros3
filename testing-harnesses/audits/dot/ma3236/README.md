# MA3236: Remove one duplicate current-object capture from CLI Stats

The first complete namespace materialization only helps count
buckets; the required reachability scan still independently
enumerates and verifies current objects. The experimental variant
read the bucket registry first and left all live-set, history and
multipart proofs unchanged. This is Stats, not Verify or GC.

Seven exact complete report scopes on a persisted shared-open
fixture passed normal/race (including empty and unknown buckets,
history, and incomplete uploads). A late on-disk namespace page
failure returned the same corruption cause with no partial report.
No timing or storage inference from that failure fixture.

At 2,048 objects the full Stats benchmark allocated 4.68→4.04 MB
and 27,022→20,854 objects per call; duplicate stock matched the
allocation baseline. Median elapsed 6.31 / 5.03 / 5.44 ms
(stock/candidate/duplicate). At 256 objects allocation was 666→591
KB with timings near duplicate stock. The clear win is allocations
with a modest elapsed signal, not an IO or GC throughput claim.

MA3242 adds a compatibility belt for the exact legacy bucket union:
observe bucket IDs in the retained verified scan as well as the
registry. It compares clean CLI binaries and keeps fusion of other
root classes separate.
