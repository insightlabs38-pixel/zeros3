# MA4166: optionally flatten the newest model root after predecessors retire

Continue MA4148's strict depth limit, publish latest first, retire all older
keys, then split a no-rewrite control from rebuilding just the optional
representation root at the same manifest UUID using its signed verified bytes
and no model basis. This does not rewrite namespace authority. Use the existing
proof, durable component flush and root publication, measure allocated bytes
before/after publish and after independent collect/repack/restart. Check signed
whole and scattered 4KiB ranges and representation depth after reopen.

Report net file-byte growth and observed allocated high-water checkpoints (not
continuous peak or device writes). This is a serial retire-then-rewrite trial,
not an online task, default, crash-cut proof, or breaking modification.
