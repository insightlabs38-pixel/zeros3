# ZeroS3 Dot research state

- Status: ACTIVE MA21: remote status, verified chunk cache, streamed ranges and replication framing.
- Branch creation base: 48f26a382e7d17e25d8c103a8df2f68284f38b4a.
- Current source pin: 923d85ad260e35c603cdb0a66255267dc7682605 (DF32 tested); close: 195bb29bddad93460d34be24b7adeec53f66a140. Same engine at close.
- Upstream DF33 heartbeat a6aaaaa is active and has the same tree as DF32 close; do not treat it as a qualified source pin.
- Lease MA21/4d356eb01f67021e; opened 2026-12-04T08:21:15+00:00; expires 2026-12-04T09:06:15+00:00. DF33 heartbeat a6aaaaa unchanged engine; Duet F19 close 4e8644d.
- LR11 working checkpoint: native authenticated two-list cache lab and six full-text sources preserved. Kube fixture was corrected below the native raw record size ceiling before completing the holdout.
- Last completed: LR11 NEGATIVE_WITH_EVIDENCE. Soft speculative admission saves remote work only below a capacity cliff; study preserved, no default change.
- Next: MA21 DF32 lines 40167–42154. Audit remote upload maintenance and replication sizing/bookkeeping; preserve wire and durability contracts.
- Publish only to audit/dot by connector; verify exact author and committer and expected-parent non-force fast-forward.
