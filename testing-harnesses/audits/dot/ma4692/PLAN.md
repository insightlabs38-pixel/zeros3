# MA4692: close the tiny-pack gap with actual live repack

Use real ext4 cold packs reachable from either one shared root or 32
different roots. Compare direct offload with existing internal DF121/122
repack consolidation at two target sizes. No CLI/default change. Verify
both the seal and signed offload, reopen and compare all body bytes.
Report actual original/repacked/stub/sidecar blocks. Measure the
authenticated constituent bytes that share one survivor's remote object
as a retention control. This is not a GC/prune run or a peak bound: it
only prices the bytes attached to that immutable remote unit.
