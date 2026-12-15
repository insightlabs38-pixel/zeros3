# MA3754: post-GC heap confirms orphan seeker retention

After reading exact compressed ranges and retaining only the 64
independent caches, Pydantic retained 3.336 MB stock vs .288 MB
with unit detachment. SQLGlot retained 2.145 vs .410 MB. All
small-cache instances admitted the seeker but not the whole table.
The 32 MiB headroom control admitted both, copied nothing, and
had identical live heap under both arms (about 4.11/4.09 MB).
These are per-process heap deltas over the fixed already-live
fixtures, not the RSS of the engine or a default-cache hit rate.

Native ordinary and smaller race lanes verified exact range bytes,
actual cache membership and copy control. Cumulative allocation
was nearly flat compared with retained heap. MA3770 qualifies a
more conservative version: detach only when the existing table
admission limit is known to reject and copied unit storage fits
a small bound; no cache size or charge change.
