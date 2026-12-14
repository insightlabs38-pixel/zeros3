# MA2896 — Clean superseded-group set qualification

MA2892 demonstrated exact deciding locations, older-group set
membership, live-byte accounting and compaction after collapsing
only adjacent duplicate group sequences. The patch changes no
physical frames, authority choices or format. Two existing consumers
need only membership and removal by whole group.

Apply independently to closed DF91 (not stacked source stamps).
Require native repeated-history reload and actual retire/compact on
ext4, matching MA2892's long-history group-tree digest; exact signed
ranges and multiple grouped/default/legacy/fault controls normal
and race, producer identity, and Linux amd64/arm64.
