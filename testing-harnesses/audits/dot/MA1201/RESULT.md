# MA1201: fair spare-slot sharing protects peers, not arbitrary revisits

**No default.** Repeated concurrent full reads of two archives at 2/3 MiB,
then independently revisited zlib peer, either archive's prefix, interior
or tail. Across 126 stores, 9,324 signed responses and all final deep
checks passed. Both locked variants had zero active-scan file evictions
in all 42 lanes each. Both kept peer returns at zero GETs, while stock
usually needed 22 GETs/557,056 bytes.

Using half the initially available slots per oversize range in addition
to the existing conditional write stabilized this particular overlap.
At 3 MiB its repeat tail traffic was 0 (Pingora) / 55,112 (curl) bytes,
versus medians 580,270 / 513,864 for the unrestricted locked arm.
At 2 MiB the half-share paid 81,920–98,304 bytes on the first prefix
lanes where unrestricted often hit disk, but recovered part of both
tail lanes.

The held-out interior is negative. At 3 MiB the half-share fetched
622,592 (curl) and 524,288 (Pingora) bytes versus stock medians of
376,832 and 491,520. Effective admitted capacity and observed costs
are separate in the matrix. These are fixed archive/read geometries,
not a fairness guarantee or a latency result. Test more spatially
distributed slots on a different archive before extending this policy.
