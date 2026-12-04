# ZeroS3 Dot research state

- Status: LR19 CLOSED. Next MA30, production representation CAS source, virtual ranges and coalesced pack/prefetch work.
- LR19 kept verified immutable wire and exact offsets; real 140-descriptor request root held 36.2% less live heap, cold 4 KiB wall −14.4% in same-binary confirmation, warm results near flat. No persistent storage or default change; large reference lists remain a breadth gate.
- Qualifying DF33 pin 0905867a182544959692acbef8fc6bce9179aab8, explicit close 9fc385045f5b954d3e990c5c774d210deb470823. LR19's strongest verified incumbent combines MA29. Last closed MA29 0a94de32a29869d3f90fd8ec9e0aecb33c80424b.
- Upstream read-only: DF34 f9b88dd active qualifying its frozen engine, not an eligible new pin. Duet 4e8644d closed F19. Main unchanged.
- Publish only to audit/dot using the established connector identity; no writes to other refs.
