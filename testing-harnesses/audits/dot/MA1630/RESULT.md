# MA1630: dry-run GC does not need deletion-path lists

DF73/74 base `6a060cad098a2347326645d02fff33bf072a0d93`.
A dry run still traverses, stats, verifies reachability and
reports exact counts and sizes. It never uses the two lists of
paths staged for deletion. Avoid accumulating those lists in
dry-run mode, leaving apply and traversal unchanged.

Seven paired rounds on each of two owned scratch stores. At
8,192 unreferenced loose records and 2,048 unreferenced
manifest files, the original retained 1,421,312 bytes of path
strings plus 11,264 string slots. The trial retained neither.
Cumulative allocated bytes fell 11,970,688 -> 11,383,000 (4.9%);
that is not an RSS measurement. The tiny control saved 1,248 B.
Timing changed little. All reports matched exactly. Apply then
removed exactly the fixture garbage and the signed survivor
range remained byte-identical.
