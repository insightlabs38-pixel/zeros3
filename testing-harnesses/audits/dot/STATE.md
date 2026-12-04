# ZeroS3 Dot research state

- Status: ACTIVE MA29, representation codec, recursive runtime and read/catalog cache.
- Run MA29/256c799384765dd3 opened 2026-12-04T11:11:45+00:00, expires 2026-12-04T11:56:45+00:00. Last completed LR18 b585690fb1da41e37224d78da025ccb50dce60a7.
- Qualifying pin DF33 0905867a182544959692acbef8fc6bce9179aab8; explicit close 9fc385045f5b954d3e990c5c774d210deb470823. Main and Duet read only.
- Upstream read-only: DF34 c8c4f11 active on cold-tier holdouts, not a new qualified pin; Duet 4e8644d closed F19. MA29 concerns independent representation machinery.
- Next: independently test common read varints, recursive path scratch, read-cache locks/FIFO and catalog ownership allocations without weakening validation, runtime caps or immutable proof.
- Publish only to audit/dot with the established connector identity.
