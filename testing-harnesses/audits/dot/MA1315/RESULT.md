# MA1315: eliminate prune cleanup's duplicate digest slice

Qualified independent add-on to MA1308, not to the streaming variant.
Cleanup now iterates the already-held prune plan when forgetting memo
entries. A missing memo returns before touching the IDs. The existing
atomic retry, copy-on-write for an existing memo, duplicate handling,
content verification, and on-disk encoding remain unchanged.

The MA1313 controlled cleanup experiment measured 2,097,152 → 0 B
allocated at 65,536 IDs with no memo and 1,311,424 → 787,136 B with a
warm memo at 16,384 IDs. This is not an end-to-end timing claim.

Five focused groups passed normally and with the Go race detector,
including the DF48 online memo tests and durable prune/replay; Linux
amd64 and arm64 built; producer wire identities were unchanged.
The two zero-fuzz patch forms reconstruct exactly the same engine:
base-alone against pinned DF69/70, or add-on against exact MA1308.
No production source or policy was changed on this branch.
