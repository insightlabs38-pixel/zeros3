# MA1761: bounded grouped status across a controlled replacement

DF79 engine blob `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`. A test-only prototype combines exact contiguous reads with the pinned-descriptor lifetime from MA1760. It pins at most 32 group descriptors for one report, checks that the grouped winner set covers the listed inventory, and uses stock when legacy data or an artificial one-descriptor limit prevents capture.

Seven alternating pairs per fixture, all 28 whole status outputs exact. Dense grouped status (640 pins, 8 descriptors) measured 1.150→0.476 ms and 663,976→349,512 allocated B. The mixed fallback prototype measured 2.538→3.263 ms and 1,170,376→1,418,064 B because it enumerated the inventory again on fallback. Do not port that behavior: a clean implementation must use the original enumeration in the fallback.

Separately, an explicit capture → append/retire/compact → read interleaving returned the exact old snapshot, while a new status and native body checks saw the current survivors. This is controlled interleaving rather than general cross-process stress. No production patch is in this checkpoint.

No engine change is needed to reproduce. Add the test to pinned DF79 and run `go test -short -v -count=1 -run '^TestMA1761BoundedPinnedAuthorityStatus$'` on Linux.
