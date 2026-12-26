# DF200 state

- Status: ACTIVE, contributor slot 1 (integrator: DF203).
- Owner token: df200-a0090d5e29ae. Lease expires 2026-12-26T07:21:32Z.
- Baseline pin: research/next 6bd62120a22fe0c636871e68e6c891da6e4f0436 (DF196_COMPLETE DF197_COMPLETE DF198_COMPLETE DF199_COMPLETE
  DF196_DF197_DF198_DF199_INTEGRATED, all leases released), engine blob 70e64a20b2d40d1ffc9bbb1d9b13b62156fa763e.
- Predecessor slot DF196: COMPLETE, READY and released, published at the pin. No recovery needed.
- **Scope: old generations of volumes and file trees in the cold and remote tier** (sections 16z, 16za, 13g).
  1. Placement by age: every generation of a typed root is a `current` root today, so it stays hot for ever, or a rule for `~volumes` sends the head away too. Older
     generations become `history` roots, the newest stays `current`, with rules per volume or tree. Same tiers from the full scan and from the live graph.
  2. Planned typed reads: maps walked a level at a time, files of an export or tar and sequential volume reads planned ahead with DF164's planner.
- Cost map on the pin (dev: 8 Django releases, 20 ms): default policy offloads nothing of 8 generations; under a cold rule an old tree of 40 MB (4.6 MB stored) is restored
  with 227-378 GETs in 5.1-5.9 s, listed in 150 ms, the first mark after a restart takes 163 GETs and 1.25 s. Packs pinned by manifests or list nodes: none online.
- Not taken: metadata kept in stubs (the disk cache holds it after one read), paged lists (no cold pack was pinned by one).
- Invariant: bytes, proofs, liveness and deletes unchanged; tiers only place; plans only start cache fills. No format, feature or record type.
- Seam: DF201 has metadata repair, DF203 lifecycle rules, DF202 machine economics. This touches `captureVolumes`, `volWalk`, `scanVolumes`, `graphVolumes`, tree and volume readers.
