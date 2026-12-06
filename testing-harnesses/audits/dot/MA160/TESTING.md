# MA160 qualification

- Exact block digests/read errors across all six sizing arms, memory
  and warm file-backed. Seven targeted native tests including V4
  block/hash binding, legacy prefix/CRC, sealed journal checks and
  current replay/reopen. Five passed under race (5.526 s).
- Vet, standalone build and exact reapply passed. Whole native
  SharedOpen used identical checkpoint digest and checked actual
  object bytes each time. No full-suite, durability or cold disk claim.
- Cumulative selected source SHA-256:
  359bf85514f352f9c7dd0b88ac2e4b682864f59a15f86f7ed4596ada8287dffb.
