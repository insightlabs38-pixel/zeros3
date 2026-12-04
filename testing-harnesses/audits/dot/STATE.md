# ZeroS3 Dot research state

- Status: ACTIVE MA30: production CAS sources, verified virtual range reads, SQLite and CAR formats.
- Run opened 2026-12-04T11:38:50+00:00; lease expires 2026-12-04T12:23:50+00:00. Last closed LR19 88f8950656fe1fe7abbf5f4fab4d9be46b335051.
- Qualifying pin DF33 0905867a182544959692acbef8fc6bce9179aab8; explicit close 9fc385045f5b954d3e990c5c774d210deb470823. DF34 f9b88dd is still active qualifying; check later without moving the frozen baseline. Main and Duet read only.
- Primary 58329–60406, storeRepSource through carSniff. Compare bounded range buffers and speculative pack work, source lifetime/length contracts, and per-SQLite/CAR planning overhead separately.
- Publish only to audit/dot through the established connector identity.
