# ZeroS3 Dot research state

- Status: CHECKPOINT. MA7 closed; MA8 next. No approval gate.
- Branch creation base: 48f26a382e7d17e25d8c103a8df2f68284f38b4a.
- Current source pin: 133703d6d8a8d7c6c6eccf4218b88877ae15ab36 (Q1 tested); close: 07639e8372ec7cbd9c1e8bdba3cad7ae7bfc97a8. Duet F18 closed at 0639bd8537e9e09bf03d58ad25831a7a3f0dd8f1.
- Owner token: released. No active lease.
- Last completed: MA7 EFFECTIVE. Exact dictionary sampling allocation reduced 79% at 64 samples; commit timing inconclusive.
- Evidence: 35 focused passes across isolated variants; byte-identical output, real fsync and duplicate controls. See MA7/README.md.
- Next: MA8, lines 13994–15991. Measure the served binary row fast path, lowercase hex scan and audit cache/journal paths.
- Publish only to audit/dot by connector, verifying exact author and committer and expected-parent non-force fast-forward.
