# ZeroS3 Dot research state

- Status: ACTIVE MA23: verified sync transfer planning and relay costs.
- Branch creation base: 48f26a382e7d17e25d8c103a8df2f68284f38b4a.
- Current source pin: 923d85ad260e35c603cdb0a66255267dc7682605 (DF32 tested); close: 195bb29bddad93460d34be24b7adeec53f66a140. Same engine at close.
- DF33 active c59a14d now changes dictionaries/window pools and remote codec support. It is not a qualified pin and was not applied to this audit.
- Lease MA23/8462998f987554fb; opened 2026-12-04T09:01:50+00:00; expires 2026-12-04T09:46:50+00:00. Use qualified DF32 unless explicitly closed upstream evidence supersedes it.
- Last completed: MA22 EFFECTIVE. Five exact changes retained plus five alternatives; worker, receive-buffer and root accounting tested separately.
- Next: MA23 continues at DF32 readSyncFileRange, lines 44110–46151 if the pin is unchanged; reconcile before claiming.
- Publish only to audit/dot by connector; verify exact author and committer and expected-parent non-force fast-forward.
