# LR585: larger authority-group holdouts reverse the apparent threshold win

DF79 engine blob `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`. Expand LR584 to 32 and 64 KiB experimental group targets, ten native cycles of 128 objects, two placements of 32 lasting objects per cycle, and three triggers. All 120 observations used normal native retain/prune/retire/compact operations, and each final 416-object survivor set reopened and verified. This is physical authority-group file allocation, not all store bytes. Copied frame bytes are engine receipts, not device writes.

| Group target / placement | Stock 0.75 and 0.55 final bytes | Stock 0.75 and 0.55 total copied frame bytes | 0.35 final bytes / copied frame bytes |
|---|---:|---:|---:|
| 32 KiB / clustered | 65,536 | 140,488 | 155,648 / 31,046 |
| 32 KiB / striped | 65,536 | 140,420 | 180,224 / 22,690 |
| 64 KiB / clustered | 49,152 | 74,954 | 155,648 / 14,022 |
| 64 KiB / striped | 49,152 | 74,882 | 159,744 / 14,022 |

The LR584 pilot's 58% reduction under 0.55 did **not** survive either larger group size: final physical bytes and copied bytes were identical to stock. Some intermediate physical allocations differed in 64 KiB cells; see the complete receipts. The 0.35 trigger retained 2.4–3.25× as much final group space despite copying much less. Also, at 0.75 the 64 KiB cases reduced final bytes and copied frames versus the 32 KiB cases but increased the peak and occupancy over the observed cycles. Group size and retention horizon matter; neither is a production-sized 1 MiB confirmation. Keep both production defaults.

No engine patch. Add the adjacent test to the pinned full root Go package and run `go test -short -v -count=1 -run '^TestLR585LargerAuthorityRetentionHoldout$'` serially on Linux. `summarize.py raw/native.log` reproduces the final, peak, cumulative occupancy and copy counters.
