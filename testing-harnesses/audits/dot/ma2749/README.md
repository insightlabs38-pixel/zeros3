# MA2749: sealed compact survivor buffers for grouped rewrite

Apply only this independent patch to exact owner engine
`fdb3c553890488ad1c9da2f38c94a96513e60944`. Multi-victim rewrite
keeps one reusable file buffer and copies deciding frame bytes
from each early victim into owned compact storage. The final
file buffer remains valid through append. The single-victim
path, data scans, CRC/identity checks, tomb handling, order and
durability barriers are unchanged.

Both native compaction holdouts reproduced the exact MA2745
report/file digests, including 540 and 2,625 copied frames and
all expected retirements. Eight focused and eight race groups
passed with real B9 lifecycle/fault/concurrent/online controls;
clean reapply, source seal, unchanged producer closures and
both Linux builds passed. The separate MA2748 append patch is
not included here.
