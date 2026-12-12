# MA2264: Repeated immutable snapshot roots bloat a full similarity build
Experiment on DF81. After native UUID sort, collapse only adjacent manifest
identities whose UUID bytes and full manifest digest match. The other scope
and fence information is unchanged. The full build's exclusive store lock
is part of the design; no refresh-path or authority-integrity rule changes.

| Real fixture | Root visits | Median paired CPU | Median paired allocated bytes |
|--|--:|--:|--:|
| 256 current objects and 24 stable snapshots | 6,400 → 256 | 0.553× | 0.565× |
| 256 distinct roots, no snapshots | 256 → 256 | 0.965× | not credited |

All 20 whole builds preserved native catalog/run bytes and successful
activation and body restoration. All five paired snapshot runs beat
control on CPU and allocated bytes. The no-snapshot case is small and
scratch pools vary; do not claim an allocation or speed win there.
The first pass supplied an incorrect trailing slash to the capture helper;
only the blocked snapshot fixture was replayed with its correct scope.
Next check mixed rolling snapshots and byte-identical bodies under
distinct manifest identities on the integrated DF82/DF83 baseline.
