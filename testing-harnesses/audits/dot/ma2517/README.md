# MA2517: materialize the local sync plan once

Start from sealed MA2510, where plans already store typed ordered descriptors.
For directory scans only, build the typed plan and the first-offset map in
one pass, and reuse the ordered roster as the unique roster until the first
duplicate. The commit sends those same immutable typed rows rather than
making a further copy. Test all exact fields, including empty and repeated
inputs, tiny and varied controls, and two authentic release archives.
Input size hints bound reservation and must not affect digest identity,
ordering, offsets, mutation checks or fallback. Method wall excludes the
receiver; separate signed fixture checks cover the changed directory path.

Focused result: all 54 A/A/B method arms preserved exact chunk digests,
first offsets, unique order and logical bytes; full signed directory
and cross-window replays passed. Tiny files lost two allocations. CMake
allocated ~35 KB instead of ~245 KB, while curl increased from ~33 KB to
~72 KB and the highly repetitive control from ~18 KB to ~203 KB. The
archive wall times did not improve consistently. The target-size reservation
is too aggressive for some files. Keep this as a tested experiment, not
a production recommendation. Isolate reservation policy before a clean
follow-up.

Two focused race tests passed for local mutation and overlapping windows.
