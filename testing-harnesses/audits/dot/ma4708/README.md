# MA4708 complete: clean binary liveness for offload planning

Standalone DF121/122 patch against `fe1f3f017942d4dcfe8c014a63dd1c8ed72c7b94`.
Offload retains the binary tables already emitted by the same
authenticated reachability scan, skipping the hex-map round trip.
The observer, pack-selection order, metadata residency, remote proof,
authority policy and placement are unchanged.

The independent cold-inline-manifest control matched every pack
usage field between the old and binary paths, positively observed
a cold pack holding a live manifest, kept it local, and read every
body exactly after signed offload/reopen. Five selected groups
passed normally and under race; two focused retire-all groups also
passed. Both Linux builds and exact forward/inverse checks passed.

[MA4698](../ma4698/README.md) supplies workload evidence: about 29%
fewer allocations in real offload planning, not uniform wall speedup.
Do not stack this producer stamp on another standalone patch.
