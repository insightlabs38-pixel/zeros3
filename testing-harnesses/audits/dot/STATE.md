# ZeroS3 Dot research state

- Status: ACTIVE LR11: authenticated range caching and request amplification.
- Branch creation base: 48f26a382e7d17e25d8c103a8df2f68284f38b4a.
- Current source pin: 923d85ad260e35c603cdb0a66255267dc7682605 (DF32 tested); close: 195bb29bddad93460d34be24b7adeec53f66a140. Same engine at close.
- Upstream DF33 claim bcd11c1 is active and has the same tree as DF32 close; do not treat it as a qualified source pin.
- Lease LR11/a473df7288c7e88a; opened 2026-12-04T08:12:36+00:00; expires 2026-12-04T08:57:36+00:00. Duet F19 closed 4e8644d; safety/restore work remains separate. DF33 is active; pin remains the last qualified DF32 engine.
- LR11 working checkpoint: native authenticated two-list cache lab and six full-text sources preserved. Kube fixture was corrected below the native raw record size ceiling before completing the holdout.
- Last completed: MA20 EFFECTIVE. Seven exact read/cache/index changes selected; a byte-exact builder alternative lost its timing screen.
- Next: LR11 seek newer work on authenticated block fetch, tiered cache geometry and request amplification. Then MA21 DF32 lines 40167–42154.
- Publish only to audit/dot by connector; verify exact author and committer and expected-parent non-force fast-forward.
