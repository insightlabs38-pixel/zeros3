# MA2680: keep the sized reply path sparse-only

Take MA2677's pre-sized branch replies only when the child level
actually uses sparse banks. A missing bank stays zero in the reply;
dense levels retain the append loop and the same reply bytes.

Five-run medians from the exact dispatcher, using CMake paths:
- 96 paths, spread parents, short digest: 6.10 → 2.05 µs.
- 2,048 paths, spread parents, short digest: 6.98 → 3.06 µs.
- All tested 4,096-path dense lanes stayed within 6% above the old
  append median; several were faster. These controls are noisy, not
  evidence of a dense speedup or a signed end-to-end latency gain.

The append, unconditional, and sparse-only replies matched byte for
byte at both digest widths, for occupied, spread, and mixed parents.
Three focused and three race groups passed, including normal signed
replication. Actual pre-projection and dense-binary peer checks are
tracked separately in MA2681.

Base is MA2674's occupancy-aware experiment
`fd0d17e64d1681424d601fdd1b4745a0b2b22736`. Apply this patch only on
that base; it has no wire or persisted format change.
