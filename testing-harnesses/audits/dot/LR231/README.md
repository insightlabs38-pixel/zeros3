# LR231: existing pin and native collection can share a fine basis

LR230 measured two pack-residency extremes. This test uses full native store authority to find out which can actually occur, without adding any wire type. Upload each official release pair to two keys. Build the same translated target in both arms. In one arm leave the base's original CDC authority; in the other, publish a proved existing `authFormPin` whose parts are the same verified CAS IDs that the target representation uses. Finish native archive placement with small packing, close/reopen, deep-verify, compare both objects whole and by 32 deterministic 4 KiB requests each, then check old/live CAS hashes.

| Family | Basis layout | CDC base not replaced | Shared pin | Original chunks remaining after shared pin |
|---|---|---:|---:|---:|
| Lua | existing CDC | 471,040 B | 471,040 B | 5/5 |
| Lua | 32 KiB | 847,872 B | 475,136 B | 0/5 |
| Lua | 8 KiB | 851,968 B | 479,232 B | 0/5 |
| nginx | existing CDC | 1,388,544 B | 1,388,544 B | 21/21 |
| nginx | 32 KiB | 2,678,784 B | 1,392,640 B | 0/21 |
| nginx | 8 KiB | 2,699,264 B | 1,417,216 B | 0/21 |

These are total allocated filesystem bytes (not logical counts), with all twelve native configurations reopened and verified. For nginx the 8 KiB shared layout is 28,672 B (+2.1%) above the CDC control; it is not a near doubling. Independently preserving both layouts *is* almost a doubling, as predicted. The native pin is a genuine shared layout option, not a claim that current policy will choose it. No planner or default change is included. Price the joint change and its write cost; check timing and maintenance/revert behavior before contemplating selection.

Reproduce on the exact MA443 overlay using the LR222 inputs and helper; copy the included source and run `LR222_INPUT=… go test -count=1 -run '^TestLR231SharedReleaseAuthority$' -v`. For source bytes per range, see LR230; lower source bytes alone do not prove lower latency.
