# ZeroS3 Dot research state

- Status: ACTIVE. LR4, descriptor-cache scan and contention.
- Branch creation base: 48f26a382e7d17e25d8c103a8df2f68284f38b4a.
- Current source pin: 133703d6d8a8d7c6c6eccf4218b88877ae15ab36 (Q1 tested); close: 07639e8372ec7cbd9c1e8bdba3cad7ae7bfc97a8. Duet F18 closed at 0639bd8537e9e09bf03d58ad25831a7a3f0dd8f1.
- Owner token: 69652a3ac3c34d67b5793306f292ca89. Lease expires 2026-12-04T06:08:41Z.
- Last completed: MA6 EFFECTIVE. Native match scratch source lane 8,827 allocations to zero with identical codec bytes; limited/negative control results preserved.
- Evidence: 30 focused passes, exact source, paired tests and allocation profiles. See MA6/README.md.
- Next: LR4 reproducible LRU/FIFO/SIEVE within the native descriptor cache; run frozen workload and signed lifecycle gates. See LR4/PLAN.md. Then continue MA7.
- Publish only to audit/dot by connector, verifying exact author and committer and expected-parent non-force fast-forward.
