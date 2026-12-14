# MA2986 · Qualified DF93 root-ordinal query patch

Exact integrated DF92/93 owner. The reader keeps the original
current/history/upload/snapshot inputs and a compact manifest
ordinal vector instead of a second array of root descriptors.
Full manifest verification, text spelling, root identity,
duplicate counts, selector behavior and wire rows are unchanged.

Nine focused groups passed normally and under race, including
the pre-DF93 independent membership oracle across encodings
and damage, concurrent signed cases, the combined DF92/93
inventory/stats oracle, snapshot table behavior, and producer
identity. Both Linux builds and exact patch reapplication
passed, with producer closures unchanged.

Artifact: `sealed-df9293-query-ordinal-roster.patch`. It has
no test switch, tagged-hit variant or unrelated storage changes.
The [matched benchmark](../ma2985/README.md) measured 73–75%
less allocated memory on the 8k × eight-snapshot cases,
not a storage format or whole-service throughput change.
