# MA1432: a dead-only retry restores reclaim while keeping the hard stage cap

Test-only ordinary GC+repack variant: if the initial stage cap fails before any pack publication, retry only independent fully dead packs through the existing carry and retirement path. The skipped live rewrite remains deferred. Placement/reconstruction and prior damaged-holder cases are excluded by the candidate guard.

| 16 KiB stage cap | Stock mixed reclaimed | Candidate pack-file bytes | Candidate allocated pack bytes freed |
|---|---:|---:|---:|
| 8 KiB object fixture | 0 | 807,728 | 811,008 |
| 24 KiB object fixture | 0 | 2,381,408 | 2,383,872 |

Both matched the stock manual GC-only follow-up without writing any replacement on the dead-only call. Allocated bytes are native file block counts for pack files, not whole-volume free space. After independent progress, the still-too-small raw-only retry correctly deferred. An 8 KiB object revived at the existing post-carry boundary survived an exact reopen; the ordinary late carry wrote 3,192 bytes, below the same 16 KiB cap. All controls verified with no abandoned current temp pack; the capacity floor was not altered by the candidate. Continue with a clean scoped patch and a revival that does not fit before selecting it for reuse.

[MA1435 qualification is on hold](../MA1435/RESULT.md). These exploratory successes don't justify applying the clean stage-retry change while a required recovery lane is unresolved.
