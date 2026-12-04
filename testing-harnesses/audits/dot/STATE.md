# ZeroS3 Dot research state

- Status: READY LR13; MA23 EFFECTIVE.
- Branch creation base: 48f26a382e7d17e25d8c103a8df2f68284f38b4a.
- Current source pin: 923d85ad260e35c603cdb0a66255267dc7682605 (DF32 tested); close: 195bb29bddad93460d34be24b7adeec53f66a140. Same engine at close.
- DF33 active 67c0461 reports passing holdout rules. It has not closed, so this audit was qualified against DF32 only.
- Lease: none. Recheck qualified upstream before claiming LR13.
- Last completed: MA23 EFFECTIVE. Seven exact changes; frame-size alternatives encounter lower idle occupancy but GC regression in signed loopback.
- Next: LR13 investigate current GC/memory-aware transfer work with process-separated native proof, then MA24.
- Publish only to audit/dot by connector; verify exact author and committer and expected-parent non-force fast-forward.
