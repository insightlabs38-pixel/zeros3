# MA2830: standalone tier-local retirement planner

The change reduces repeated descriptor scans while holding the same
locks. It leaves direct search in place below 4,096 descriptors, eight
planned targets, or when at most two active targets remain. Above those
limits it scans the descriptor table once against small per-tier lists.
Both paths preserve the same physical IDs, final retirement bits,
retire-entry flags and publication order. It does not add the separate
hashing variant or change the on-disk format.

Seven groups passed normally and under race, including dense guard
boundaries, canceled and repeated targets, native concurrent
maintenance, pre-existing readers and producer identity. Linux amd64
and arm64 builds passed, producer closures stayed unchanged and the
patch reapplied with no fuzz.

[MA2828](../ma2828/README.md) is the relative planner CPU evidence,
not live lock or full-maintenance timing. [Caller geometry](../PACK-RETIREMENT-AUDIT-HANDOFF.md)
notes that the default online target limit is eight.
[Patch](sealed-tier-local-retirement.patch) · [race](raw/race.log.gz).
