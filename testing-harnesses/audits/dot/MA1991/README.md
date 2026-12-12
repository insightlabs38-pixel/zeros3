# MA1991 — bounded grouped reads in private local restore

A local restore can coalesce adjacent payload spans inside one
remote bundle. It uses the existing signed range reader, keeps
original local header and index bytes, and uses the same per-pack
spare check, sync, exact pack verification and atomic rename.
The final restored store still undergoes the existing deep
reachability verification. No pack, bundle or inventory format
changes.

The grouped path is private to local restore: standalone recall
keeps its original per-pack order and error behavior. Empty or
sparse groups with no request savings use stock. A group must
fit the bounded planner and add at most 1% wire bytes, with no
individual separator over 4 KiB. The buffer competes in the
existing process-wide scan budget.

Signed loopback public restore: 8 ordinary packs remained 8 range
GETs, 32 bundled packs used 9 GETs, and all acknowledged objects
matched. [LR630](../LR630/) separately checked every full pack byte,
wire accounting and the sparse-survivor negative control.
Native engine Git blob: `bb9b4d5af86b9fe08dc2782c1bcd3dfb2ff40b35`.

Nine focused, eight race, and both Linux builds passed.
Patch applied with zero fuzz and original producer sums stayed exact.
