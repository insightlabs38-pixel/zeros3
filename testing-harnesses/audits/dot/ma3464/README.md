# MA3464: complete delta planning points to larger downstream costs
Exact signed source bodies and dry delta decisions matched on both
pinned release families. Warm plan CPU profiling excludes fixture
construction and the first reference pass. Cumulative allocation
profiles subtract a pre-pass snapshot.

Constructor parent views attribute 655 MB of 2,043 MB sampled curl
allocations (eight passes, ~32%) and 212 MB of 596 MB CMake (16
passes, ~36%) to the pack compressor constructor. Almost all the
flate writer construction in this profile reached that constructor,
not the separately pooled xdFlateGet path. Independently, LZRC
publication recoding accounted for about 30% of curl and 41% of
CMake CPU samples inclusive. Those overlapping sample percentages
are not removable time or a speedup prediction.

Start with a pass-owned pricing compressor: the target loop is
serial, its workers join before pricing, and pricing retains only
encoded lengths. MA3470 tests exact bytes/plans and this access
pattern before recommending any default.
