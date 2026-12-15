# MA3930: bounded reuse across real signed delta frames

Signed CAR1/2 descendants had one or four valid COPY frames. Native
priced direct authority replay with the same signed recipe, then
verified clipped and whole signed bytes with no fallback. Both
normal/race passed all six geometries. Shared capacity is aggregate,
not per base, and verified extent identity and declared length remain
checked. The engine and branches upstream were not changed.

| Four-frame working set | One shared slot | Two shared slots | Four shared slots | Per base |
|---|---:|---:|---:|---:|
| Same extent in two bases | 35,644 B | 35,644 B | 35,644 B | 71,288 B |
| Two disjoint extents | 220,308 B | 55,077 B | 55,077 B | 55,077 B |
| Three disjoint extents | 363,648 B | 363,648 B | 90,912 B | 90,912 B |

Four slots held up to 90,915 B here, below its 256 KiB cap. One frame
gained nothing from extra slots in these cases. The signed verifier
proved behavior, not wall-time or prevalence; wide/mixed-length
eviction holdouts are needed. No default or combined claim.
