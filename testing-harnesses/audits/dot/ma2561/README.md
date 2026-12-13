# MA2561: Verify does not consume either post-scan manifest digest index

Reachability compares each rooted manifest checksum before adding
its UUID to the live set. Later Verify work uses UUID membership,
the distinct chunk table, decoded retained manifests, representation
faults and authority rosters. Verify never uses the auxiliary UUID
to digest map or the reverse digest set for inline manifests. Omit
only those two results for Verify, not any read/check or result
field. Stats, GC, and normal live-set callers retain both indexes.

Compare full shallow and deep Verify reports and allocations against
duplicate stock controls on the 120k native fixture. Check normal
scan indexing independently, an inline mixed root store and the
existing native physical/logical damage and GC tests. If a Verify
consumer is later added that needs a digest live set, it must use
the full scan options; this result is intentionally not a GC input.

The initial guard changed the later capacity hint but left an early
empty map constructor; callers without the hint then grew that map
during collection and used more memory. The direct index-existence
control caught it. Remove the redundant constructor, leaving the
single capacity-sized allocation for normal live-set callers.

All 18 full shallow/deep receipts returned the same report within
each mode. Shallow allocation medians: 211.7/211.6→191.0 MB.
Deep: 232.0/232.1→211.4 MB. The candidate consistently saves
about 20.6 MB of cumulative allocations, not a measured resident
memory reduction. Wall time is secondary and too noisy for a
strong claim. Both real loose/inline fixtures kept the normal GC
indexes, returned no Verify-only maps, and produced identical
reports. All five scope/compatibility groups passed.

The four targeted race groups also passed. The result applies to the
official DF86/87 engine composed with MA2556, with no alteration of
root checks, format, physical reads, or independent digest policy.
