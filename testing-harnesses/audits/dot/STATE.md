# ZeroS3 Dot research state

- Status: ACTIVE MA20: remote read and verified offload hot paths.
- Branch creation base: 48f26a382e7d17e25d8c103a8df2f68284f38b4a.
- Current source pin: 923d85ad260e35c603cdb0a66255267dc7682605 (DF32 tested); close: 195bb29bddad93460d34be24b7adeec53f66a140. Same engine at close.
- Lease MA20/b4be1352be8dae51; opened 2026-12-04T08:02:53+00:00; expires 2026-12-04T08:47:53+00:00. Duet F19 closed 4e8644d; remote destructive-lifecycle follow-up kept separate.
- MA20 working checkpoint: eight read/cache/index candidates preserved; local equivalence and native qualification pending.
- Last completed: MA19 EFFECTIVE. Seven exact tier/cache/range candidates selected and one qualified fill alternative held back.
- Next: MA20 DF32 lines 38101–40166, remote reads, prefetch, disk cache and lifecycle administration. Investigate exact read/cache-path improvements; no external traffic or duplication of Duet destructive-lifecycle findings.
- Publish only to audit/dot by connector; verify exact author and committer and expected-parent non-force fast-forward.
