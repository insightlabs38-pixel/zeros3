# MA1631: keep deletion paths only on applied GC

Pinned DF73/74 `6a060cad098a2347326645d02fff33bf072a0d93`,
engine blob `e3eadf8b8ed222f4d2b3266d65b42f0be0ab11c5`.
[Standalone patch](gc-dry-run-no-path-retention-df7374.patch).

Offline dry runs preserve the same complete directory walk,
metadata reads, reachability and reclaim report. Only the two
unused path lists are omitted. Apply uses the same lists,
safety proof, traversal order and deletion routines as before.
No format, runtime policy or thresholds change.

[MA1630](../MA1630/RESULT.md) measured 4.9% less allocation
and no path retention at the report boundary with 10,240
unreferenced files, versus 1.42 MB of path text plus string
slots. This is not a whole-process RSS or CPU claim.

Normal and race controls verify exact repeat reports, deletion
of only the expected scratch artifacts, signed live ranges,
and intact medium-pack GC. Both Linux builds and zero-fuzz
patch application, with an unchanged producer checksum table.
