# ZeroS3 Dot research state

- Status: ACTIVE MA28, portable bundle reader, verify/import and delta plumbing.
- Run MA28/92124a54c6d916c1, opened 2026-12-04T10:51:24+00:00, expires 2026-12-04T11:36:24+00:00. Last complete: LR17 0b9e6a94592a343eb92f2ba14bb40b0d9c2f4c0f.
- Qualified DF33 0905867a182544959692acbef8fc6bce9179aab8, explicit close 9fc385045f5b954d3e990c5c774d210deb470823. Main and Duet remain read-only.
- Next: examine size-aware read/scratch, lazy record diagnostics, owned manifest validation and repeat DEFLATE state. Preserve full digest/EOF, parser length limits, normal signed import/restore behavior.
- Publish only to audit/dot via established connector identity.
- Checkpoint: 13 exact native verification/import receipts across full, delta and changes-only inputs. Five-pair initial stack reduced catalog verification allocation 77.5%, tiny verification 90.8%, and allocation on a 120 MB native bundle 20.6%. Separate scratch variants, record diagnostics, repeated inflater state and exact import identity are running.
