# MA2908 · Clean candidate normal proof, race still running

All 11 native normal groups passed. Three no-write maintenance calls
made no copy and kept the physical ext4 tree and allocations unchanged.
After actual 90% retirement, three groups were compacted with the
expected 230,400 copied bytes, 4,710,511 gross bytes removed, and
exact retired output tree. The 96 signed ranges all matched.

A separate open peer indexed the formerly active group, saw that
same group seal from another store handle, then agreed with a full
reload on frame/live/tomb counters across four groups. Existing
cross-process, online maintenance, grouped faults, concurrent group
reads, active-group reclaim and producer tests passed normally.
Standalone patch is not yet released: race and both Linux builds
are still queued or running.
