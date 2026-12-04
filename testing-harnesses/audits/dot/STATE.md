# ZeroS3 Dot research state

- Status: ACTIVE LR9: evaluating window preparation scheduling.
- Branch creation base: 48f26a382e7d17e25d8c103a8df2f68284f38b4a.
- Current source pin: 923d85ad260e35c603cdb0a66255267dc7682605 (DF32 tested); close: 195bb29bddad93460d34be24b7adeec53f66a140. Same engine at close.
- Lease LR9/dbceedb35095256d; opened 2026-12-04T07:17:53+00:00; expires 2026-12-04T08:02:53+00:00. Duet F19 latest inspected 0844832: write-time representation holdout research, separate from offline stage loops.
- LR9 local holdout configuration frozen; native bytes and timing lab preserved under LR9/lab. Screen used development source and synthetic controls only. Full holdout running separately.
- Last completed: MA16 EFFECTIVE. Six independent byte-exact pack variants selected; a bounded index removes about 1 MB/large finalization and a logical-size-only staging row removes 4.20 MB retained at the first prepared compressed window in the local control.
- Next: LR9 deadline/resource-aware preparation scheduling within exact physical windows, or the strongest nearby candidate supported by recent primary research. Hold codec, write order, worker budget, sealing barriers constant. Follow with MA17 DF32 lines 32118–34160.
- Publish only to audit/dot by connector; verify exact author and committer and expected-parent non-force fast-forward.
