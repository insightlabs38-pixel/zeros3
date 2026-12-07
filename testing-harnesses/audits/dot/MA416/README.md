# MA416: stop sparse winning frames from pinning entire compaction victims

**Complete, retain candidate but do not select.** After a full unchanged scan of one candidate group, copy winning frame views into one own-size buffer only if the group is large and winners occupy at most a third of backing capacity. All frame bytes and order are identical; original scanning, damage refusal, publication, durability and unlink order remain unchanged. Dense groups use identical views.

Across 14 native-framed but synthetic groups, 25% live kept 11.12 → 2.76 MB in frame backing capacity; one surviving frame per group kept 11.12 → 0.46 MB. These are retained backing capacities, not observed process RSS or peak. The extra copies increased complete scan allocations: at 25% live, 11.19 → 14.06 MB; at 4% live, 11.18 → 11.76 MB. No consistent timing win from the microbench. Native B9 lifecycle/fault/frame-scan and B10 damage refusal passed, but realistic full compaction peak has not been measured. Do not select without an actual pressured many-victim native run demonstrating lower high-water or pause cost.

Reproduce on MA411: apply candidate.patch, copy the test, run go test -run '^TestMA416CarryExact$' -bench '^BenchmarkMA416Carry$' -count=3 -benchtime=100ms.
