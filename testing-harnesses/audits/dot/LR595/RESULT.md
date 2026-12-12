# LR595: one wrong lifetime assignment pins a native segment

Native DF79 paired follow-up to LR594. Same 128 × 384 KiB objects and one controlled rotation at the short/long cohort boundary. Move zero, one, or four long-lived objects before the rotation without changing the survivor set. A fourth lane has perfect object classification but all objects share an exactly equal 256 KiB prefix. Two rotated repeats. Removed short roots with normal prune + offline GC, then ran native repack and verified all 256 reopened signed ranges.

| Layout | Post-GC allocation | Repack bytes written | Post-repack allocation |
|---|---:|---:|---:|
| Distinct, perfect classification | 12.780–12.784 MB | 0 | 12.780–12.784 MB |
| Distinct, one late survivor assigned to short cohort | 46.297 MB | 394,277 | 12.780 MB |
| Distinct, four long-lived intrusions | 50.635–50.639 MB | 1,576,244 | 12.775 MB |
| Shared prefix, perfect object classification | 26.890–26.894 MB | 186,749 | 6.980–6.984 MB |

Whole-pack GC needs all records dead. One longer-lived object pinned about 33.5 MB despite matching the correct birth cohort for 127 other objects; copying its surviving data in repack was relatively cheap. The shared prefix pins short data even after perfect object classification because the chunk's lifetime is governed by surviving references, not just its first object. A good placement policy still needs selective repack and must account for misclassification, as [DOGI](https://www.usenix.org/system/files/fast26-kim-jeeyun.pdf) motivates. [DisCoGC](https://www.usenix.org/system/files/fast26-bian.pdf) can discard stale physical regions before compaction; we did not test that mechanism because altering bytes would invalidate ZeroS3's existing immutable pack transcript. No default or classifier change.

Reproduce at pinned DF79 root: `go test -short -v -count=1 -run '^TestLR595LifetimeMisclassification$'` with **GOTMPDIR** on ext4.
