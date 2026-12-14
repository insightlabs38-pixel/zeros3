# MA2881 — Do not interpret the advised run as a cold-page test

All 16,440 sampled pages remained resident in each of the 14
opens after successful private advice. The filesystem surface
check explains the problem: Go's runtime test fixture root was
tmpfs even when the caller's TMPDIR was ext4. A synced private
16 MiB file's 4,096 pages all evicted on workspace ext4 but none
on runtime tmpfs. No other process or global cache was touched.

The 84 signed responses and all physical pack bytes matched as
before. Treat the performance numbers as another warm-filesystem
receipt, not media evidence. [MA2887](../ma2887/PLAN.md) explicitly
uses ext4 and observes residency. [LR811](../lr811/PLAN.md) rechecks
the separate disk-format model on ext4 too.
