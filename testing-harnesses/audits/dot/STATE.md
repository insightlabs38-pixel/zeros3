# ZeroS3 Dot research state

- Status: ACTIVE. MA11, checkpoint publish/replay and root commit.
- Branch creation base: 48f26a382e7d17e25d8c103a8df2f68284f38b4a.
- Current source pin: 133703d6d8a8d7c6c6eccf4218b88877ae15ab36 (Q1 tested); close: 07639e8372ec7cbd9c1e8bdba3cad7ae7bfc97a8.
- Owner token: 3beed8e6651dad808289e928b39accbe. Lease expires 2026-12-04T06:48:44Z.
- Last completed: LR6 at bff725078cd2858aafb2faeda8ab9caaefd92588.
- Next: audit source 19916–21930; compare checkpoint hash buffer/work scheduling, strict JSON replay and the root batching/publication boundary. Keep exact validation and durable sequencing.
- Publish only to audit/dot by connector; verify exact author and committer and expected-parent non-force fast-forward.
