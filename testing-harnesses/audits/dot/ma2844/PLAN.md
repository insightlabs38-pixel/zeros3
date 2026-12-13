# MA2844: use the real pack index worker after a large scan

The compatible kernel favored right-sizing / a tiny exact array after
a wide pack, but the first trim implementation added cost on wide-only
work. Include a demand-hint variant that leaves the standard deferred
clear in place. Reopen valid native packs from disk with the actual
index worker: one 210,434-record file, one 4,096-record file and eight
native 96-record files. Counterbalance all four controls in one
binary and independently confirm exact locator rows.

Distinguish ordinary fresh small workers, carries after a wide pack,
and wide-only control. This is the pack-index worker, not whole
service startup. No index, digest rule, or pack format changes.
