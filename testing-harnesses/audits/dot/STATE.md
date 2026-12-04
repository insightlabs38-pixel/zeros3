# ZeroS3 Dot research state

- Status: READY for MA24; LR13 completed, no active lease.
- Branch creation base: 48f26a382e7d17e25d8c103a8df2f68284f38b4a.
- Current source pin: 923d85ad260e35c603cdb0a66255267dc7682605 (qualified DF32); close: 195bb29bddad93460d34be24b7adeec53f66a140, same engine.
- DF33 engine frozen for qualification at f68e8f6; no close seen during LR13. Recheck current research and Duet before claiming MA24.
- Last completed: LR13 NEGATIVE_WITH_EVIDENCE for changing the default. Separate-process client RSS drops ~25% on MA23 stack with the smaller pool, but primary p95 gate missed on Kubernetes and CPython. Soft limit retest did not rescue. Request-writer forwarding cannot pierce HTTP length wrapper.
- Next: MA24 pack/finalization or remaining adjacent native source. Claim with lease after current branch/source conflict review.
- Publish only to audit/dot by connector; verify exact author and committer and expected-parent non-force fast-forward.
