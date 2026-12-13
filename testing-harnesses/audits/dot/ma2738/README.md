# MA2738: immutable prefix filter for large pack publication

A new pack currently searches every pack descriptor for the same
active tier/ID. Use a strictly negative hint over an immutable
prefix: positive hints and the trailing unfiltered suffix still
use exact tier/ID and gone-state checks. The filter follows only
unchanged prefixes and is dropped when a segment seal changes an
included descriptor. No persistent index or format changes.

The 65,000-row filter used 64 KiB and sent 598 of 19,464 absent
probes to the exact scan (3.1%). Every included identity hit the
filter. Exact transitions also covered different tiers, suffix hits,
retirement/republish and both sides of a segment identity change.
2,080 real packs were published and every payload read after reopen.
Eight focused and eight race checks passed.

The 65K isolated 90%-new mix moved from about 491 to 27 µs per
lookup. Constructing the 64 KiB filter took about 1.00 ms on the
paired-run host, with outliers. Startup and tail rebuilding occur
under the publication lock, so this is a reusable tested prototype,
not a whole-publication speedup claim. MA2740 tests actual file
publication including the first and tail operations.
