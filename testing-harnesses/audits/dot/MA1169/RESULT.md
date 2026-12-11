# MA1169: dense native small-object index follow-up

**Decision: scoped allocation improvement; hold integration.** Two stores
each wrote 1,024 independent objects; sealing every 128 gives eight real
segment packs each with up to 256 rows. The first attempt expected the
loose-chunk compactor to publish packs, but all records were already in its
native segments. The corrected fixture seals them directly, and none of
the old synthetic pack-writer results were rerun.

The 1 KiB lane used 7.95% less temporary allocation; 8 KiB used 1.82%
less. Four paired CPU runs crossed parity in both cohorts. Probe bytes
(1,336,197 and 8,676,244 respectively) and all eight pack decisions were
identical in every arm. Twelve selected signed reads and both deep Verify
passes were exact. This supports the narrower dense-pack memory
observation, not a general latency or rewrite claim. Unlike the helper
microbenchmark, native data encoding remains a significant cost.
