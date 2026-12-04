# ZeroS3 Dot research state

- Status: ACTIVE MA27, operator tooling and bundle export.
- Run MA27/b1d403a2b6b5197e, opened 2026-12-04T05:30:28-05:00, expires 2026-12-04T06:15:28-05:00. Last complete: LR16 769ebefc05cd845f83427c306677e29c80b29a30.
- Qualified DF33 0905867a182544959692acbef8fc6bce9179aab8; engine SHA-256 f1fcbb9ccdbb77b76fe5268f005cdfe966f730c2aa1a88945c21fa6c9f5bf805. Close 9fc385045f5b954d3e990c5c774d210deb470823. Duet 4e8644d and main unchanged.
- Next: isolate bundle manifest validation, repeated chunk planning and atomic write buffering; characterize cursor/report/admin tooling and preserve proof behavior. Related patches stay under MA27.
- Publish only to audit/dot via established connector identity.
- Checkpoint: 30 byte-identical native full/delta/changelog exports across five pinned fixtures. Four-path stack reduced snapshot catalog export time; decomposing and checking longer/larger cases. Separate dense chunk planning and cursor controls are implemented and running.
- Second checkpoint: atomic buffer controls, five paired migration results (17–32% faster), dense actual-copy receipts and decomposed native plan/export. Integrated focused, CLI, paired full/atomic and race qualifications remain in-flight. Experimental density patch is separate.
