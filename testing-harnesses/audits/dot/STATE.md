# ZeroS3 Dot research state

- Status: ACTIVE. MA6 native codec and pack descriptor cache.
- Branch creation base: 48f26a382e7d17e25d8c103a8df2f68284f38b4a.
- Current source pin: 133703d6d8a8d7c6c6eccf4218b88877ae15ab36 (Q1 tested); close: 07639e8372ec7cbd9c1e8bdba3cad7ae7bfc97a8. Duet F18 closed at 0639bd8537e9e09bf03d58ad25831a7a3f0dd8f1.
- Owner token: ea2de1c41cb64b28bdc787890398f072. Lease expires 2026-12-04T06:03:18Z.
- Last completed: MA5 LIMITED. Smaller native span allocations, promising short-period inflate kernel, and two rejected locator variants.
- Evidence: independent apply/revert, native and existing focused regression suites, repeated controls and negative results. See MA5/README.md.
- Next: MA6 10067–12018. Full source slice read; four candidate patches and reproducible native tests preserved. Qualify and measure before proceeding to LR4/MA7. No inter-batch approval.
- Publish only to audit/dot by connector, verifying exact author and committer and expected-parent non-force fast-forward.
