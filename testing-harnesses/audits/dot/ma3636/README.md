# MA3636: build cache-retirement membership on the small side
The maintained result is the same exact ordered retired
digest sequence, including duplicates and the wholesale
zero tag. Current and retained roots agree. Real precise
prune, shared roots and malformed/absent replay tests passed
ordinary and race. Timed method excludes preparing input
arrays and is not a whole prune command benchmark.

65,536 kept, 256 removed: both stock medians 83.94 MB
per eight calls versus .148 MB on the small-digest side,
whether or not some digests overlap. Elapsed median about
62–65 ms to 7 ms. A singleton straight comparison often
helps further; no advantage of four scans is assumed.
Equal-size dense controls keep the existing map algorithm
and allocation. MA3648 qualifies singleton + smaller-side
while keeping all existing durable paths.
