# MA2944 · Keep compact completed nodes, not authority-record summaries

Beyond MA2939's merged successful-mark map, retain only verified
size and depth in that map and release each completed full record
from the pending cache. Later aliases and base-size checks reuse
those facts. Preserve the original bounded map-based active path
and all dependency, fault and graph checks.

| Ext4 reachability fixture | Allocations beyond merged control | Paired CPU |
|---|---:|---:|
| Dense with aliased objects | 0.919× (7/7 lower) | 0.946× (4/7) |
| Mixed with 1,024 orphan records | 0.937× (7/7) | 0.880× (7/7) |
| Lean authority | 0.999× (7/7) | 0.862× (5/7) |

Lean allocation was effectively unchanged; don't extrapolate its
CPU result. All 240 signed ranges (including alias keys), exact
reachability, physical authority files, and additional delta
and live-graph controls passed. MA2950 qualifies the merged
compact state against the already tested wide-roster branch,
without the held fixed-stack variant. Replay: `bash ma2944/run.sh`.
