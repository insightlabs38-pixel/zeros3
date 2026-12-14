# MA2939 · Merge redundant authority reachability metadata

A successful mark puts the same SHA in visited/live and writes
its depth to a third map. Fold those into a typed done map without
changing fault precedence, dependency order, root counting or
snapshot behavior. Independently test the bounded path stack:
authHardDepth is four, and only the active prefix of the stack may
participate in exact cycle detection. Match the legacy cycle
check before the depth error; never truncate graph validation.

Measure dense/mixed/lean actual extent-backed scans separately
beyond the clean MA2929 listing. The [GogetaFS FAST '25 paper](https://www.usenix.org/system/files/fast25-pan.pdf)
motivates consolidating metadata for the same key; this study
changes transient memory only, without adopting its disk layout
or fingerprints. A simple positive allocation result does not
qualify delta or graph lifecycle; use existing dependency tests
and independent held-out shapes before a release.
