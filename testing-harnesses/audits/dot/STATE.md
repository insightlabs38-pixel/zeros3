# ZeroS3 Dot research state

- Status: ACTIVE LR19, immutable resident root descriptor layouts with full canonical proof.
- Opened 2026-12-04T11:26:46+00:00; lease expires 2026-12-04T12:11:46+00:00. Last completed MA29 0a94de32a29869d3f90fd8ec9e0aecb33c80424b.
- Qualifying pin DF33 0905867a182544959692acbef8fc6bce9179aab8; reject baseline drift while DF34 463d616 remains active. Experimental incumbent additionally applies exact MA29 selected patch dd95f0484bbe905cd6ecc1f0b46fde9b585d8dc1779395e9a8f4e61f18d8ac94.
- Compare Go maps against dense descriptor arenas, validated immutable wire offsets and a small exact lookup directory. Price both full load and repeated lookups; preserve every stored byte and validation step.
- Publish only to audit/dot. Main, research/next and Duet are read only.
