# ZeroS3 Dot research state

- Status: ACTIVE. MA7, segments, manifests and dictionary sampling.
- Branch creation base: 48f26a382e7d17e25d8c103a8df2f68284f38b4a.
- Current source pin: 133703d6d8a8d7c6c6eccf4218b88877ae15ab36 (Q1 tested); close: 07639e8372ec7cbd9c1e8bdba3cad7ae7bfc97a8. Duet F18 closed at 0639bd8537e9e09bf03d58ad25831a7a3f0dd8f1.
- Owner token: 1097c67f5f964aab912fc3f40b5af1c7. Lease expires 2026-12-04T06:11:42Z.
- Last completed: LR4 LIMITED. SIEVE improves stable scans/skew but loses at workload shifts; default LRU stays.
- Evidence: all native policies passed signed retirement, segment seal/move and focused race. See LR4/raw/ and LR4/SOURCES.md.
- Next: MA7 12019–13993. Four independent candidate patches and a reproducible native harness are preserved. Finish the declaration coverage and tests before moving to MA8.
- Publish only to audit/dot by connector, verifying exact author and committer and expected-parent non-force fast-forward.
