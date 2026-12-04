# ZeroS3 Dot research state

- Status: MA29 CLOSED, next LR19 (compact immutable root descriptor representations and full-proof narrow reads).
- MA29 run 256c799384765dd3 covered the representation parser, recursive runtime, index, catalog, descriptor codec and root lifecycle. Isolate FIFO lifecycle fix first; packed whole-read benefits did not generalize. Tests, negative variants and exact patches are under MA29.
- Qualifying pin DF33 0905867a182544959692acbef8fc6bce9179aab8; explicit close 9fc385045f5b954d3e990c5c774d210deb470823. Main and Duet read only.
- Upstream read-only: DF34 463d616 active on cold-tier oracle-regret attribution, not a new baseline; Duet 4e8644d closed F19. MA29 machinery is independent.
- Publish only to audit/dot with the established connector identity.
