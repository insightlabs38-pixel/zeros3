# ZeroS3 Dot research state

- Status: ACTIVE MA25: projection queries, recursive native transfer windows and snapshot descriptor.
- Source: 923d85ad260e35c603cdb0a66255267dc7682605 (qualified DF32), explicit close 195bb29bddad93460d34be24b7adeec53f66a140, identical engine.
- Upstream read-only check: a215479 DF33 active: e5f61c9457aa91a9db494c2411c109ae fix selector data race found by targeted race; DF33 active, no qualified close. Duet 4e8644d F19 negative; main 2ac9cab unchanged.
- Lease MA25/b86b7c62e6bd98a2 opened 2026-12-04T09:48:00+00:00; expires 2026-12-04T10:33:00+00:00. Verify live token and expected-parent pointer before publication.
- Last completed: LR14 6a40705d7190384f1881ac5fa02979ac02ed4445; bounded overlap promising, no default change.
- Next: exact projection multiset and merge vs real signed transfer and snapshot controls; go beyond single hot path as in MA25/PLAN.md.
- Publish only to audit/dot by connector with exact author and committer.
