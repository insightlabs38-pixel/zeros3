# ZeroS3 Dot research state

- Status: ACTIVE LR13: low-memory signed relay, allocation sources and GC attribution.
- Branch creation base: 48f26a382e7d17e25d8c103a8df2f68284f38b4a.
- Current source pin: 923d85ad260e35c603cdb0a66255267dc7682605 (DF32 tested); close: 195bb29bddad93460d34be24b7adeec53f66a140. Same engine at close.
- DF33 active 67c0461 reports passing holdout rules. It has not closed, so this audit was qualified against DF32 only.
- Lease LR13/c8f84c05a7e0c7ad; opened 2026-12-04T09:15:23+00:00; expires 2026-12-04T10:00:23+00:00. Use same qualified DF32 engine for controlled MA23 attribution unless upstream has a verified close.
- Last completed: MA23 EFFECTIVE. Seven exact changes; frame-size alternatives encounter lower idle occupancy but GC regression in signed loopback.
- Next: LR13 frozen matched signed relay topology and memory controls are in progress; then resume MA24.
- Publish only to audit/dot by connector; verify exact author and committer and expected-parent non-force fast-forward.
