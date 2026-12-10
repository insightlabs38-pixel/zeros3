# MA1119: split the Parquet recipe head from the verified member table

**Hold the path as an allocation experiment.** Serving currently copies the opaque head and reconstructs the digest suffix. The prototype validates the same head against the already opened representation's member table. It retains the head for replay, validates the declared count, stored roles and exact head exhaustion, and leaves the portable recipe format, full fallback, and Verify path unchanged.

Normal and race each verified 72 signed 4 KiB reads across two wide representations and real V2+Brotli, with both modes resident at 2 MiB. Row shape, digests and columns matched; a short table and duplicate table were rejected. Deep Verify did not reuse the serving memo. The wide pair's charged typed sizes remained 478,760 bytes each under conservative accounting. The small typed charge fell from 19,688 to 17,000; total signed charge fell by the same 2,688 bytes. No physical heap or alias subtraction is claimed.

Across three rotated cold comparisons (12 parses per arm), allocation was 0.785×/0.785× wide and 0.407× narrow. CPU was 1.53×/1.09× wide and 1.00× narrow; do not treat the allocation win as a speedup. Signed phase is correctness and admission only. Keep the standard MA1106 implementation separate; reconsider with an attributed CPU profile or test a simpler exact-size join control.
