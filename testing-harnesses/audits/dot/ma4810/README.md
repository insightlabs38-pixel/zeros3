# MA4810: qualified guarded restore preparation slab

Fresh single DF123/124 stamp 0e9c838d2f344d46dc38f13fab70e3f51fd0565f from owner
f6020da0439d4ae0cfb017bd66b943afba88cefd. Retains the tested
ring and only enables a preparation-record slab when the workload
wraps the whole window. Small restores use the prior one-record
per entry path. Each ready/describe channel is fresh; a retired
record's captured fields are cleared after ready and synchronous
commit/rewitness. No decline/witness or transport change.

Eight ordinary and eight race groups, three focused retire-all,
checked Linux amd64/arm64 builds, and an exact inverse. These
covered guard edges and slot cleanup, DF89 legacy/paged restore
order on conflict and deletion, DF100 witness, DF121 same-store
batching and FB02 session behavior. Capacity-safe regular alternate
outputs avoided consuming available ext4 during cross-builds.

MA4806 found a sizeable reduction in isolated record/notification
setup. This is not a whole-restore latency, allocation, or RSS claim.
Do not stack this stamp with MA4800 or other candidate patches.
