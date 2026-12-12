# MA2035: index eviction order only for large tracked cache rosters
DF80/DF81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`.
Patched engine `93e7312e1c2a47843e104adb06e686e829fb0130`. The first 256 files use the existing
scan and preserve normal descriptor behavior. Beyond that, seed an
exact recency list once and remove oldest eligible files in constant
selection time. File deletes, charging and prior-process fallback
remain unchanged. Not an engine format/default setting change.

Actual ext4 parity tests at 64, 512 and 4,096 files include touches
before threshold, excluded keep files, distinct handle caps, forget,
and the previously untracked object order. The controlled always-on
prototype reduced a 4,096-file eviction burst from 86 to 16 ms
(MA2028); this does not imply every serving hit is faster. MA2032
found possible warm-hit overhead at small cardinality, motivating
the narrower threshold instead of the always-on variant.

Five focused, four race checks and both Linux builds. Independent
patch. When stacking, regenerate source identity and rerun checks.
