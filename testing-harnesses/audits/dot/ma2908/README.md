# MA2908 · Standalone fix for fully-live authority group rewrites

**Select on closed DF91.** Reclamation now distinguishes all-live
record-only groups from groups with stale frames or tomb work.
Track only validated frame bytes and whether a tomb appeared.
Existing decisions for stale, damaged, empty and tomb-bearing
groups are unchanged. No disk format, flush ordering, or new
maintenance threshold.

[MA2906](../ma2906/README.md) measured 2,097,216 bytes of live
frames copied on each of three idle passes with no ext4 space
gain. The clean patch made all three calls no-ops and preserved
the native group tree. After 90% retirement it still compacted
three groups, copied 230,400 bytes and produced the exact
qualified retirement tree. All signed ranges matched (96 per run).

Eleven focused normal and race groups passed, including independent
incremental peer versus full-reload accounting, real cross-process
updates, online/concurrent reclaim and group faults. Both Linux
architectures built; producer closure checksums stayed identical.
Apply `sealed-df91-skip-fully-live-group-rewrites.patch` to the
pinned DF91 tree, not atop another source-stamped patch. Reproduce
with `bash ma2908/run.sh`; receipts in `raw/`.
