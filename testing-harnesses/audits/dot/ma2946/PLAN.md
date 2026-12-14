# MA2946 · Compose the tested DF91 maintenance and proof changes once

Start from the exact MA2943 maintenance bundle (which includes
MA2931). Bring in the qualified large roster (MA2938), exact
per-object closure context (MA2940), and disposable Repack proof
scratch (MA2941). These are audited engine source grafts, then
one regeneration of the source stamp. No stacking standalone
stamp hunks. Keep all candidate format/heuristic changes, deferred
migration, and MA2939/MA2944 experiments out.

Gate on each prior native race and Linux qualification. Re-run
the actual grouped/reclaim, reachability, typed delta Copy/Restore,
and raw/blocked Repack checks on the combined engine, plus advisory
peer/snapshot or legacy controls and both Linux builds. Exact bytes
do not imply timing gains add together. Keep standalone patches
as alternatives if one interaction fails.
