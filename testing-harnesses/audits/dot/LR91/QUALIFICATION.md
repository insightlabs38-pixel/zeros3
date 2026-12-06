# Qualification

- 72 clean native loopback cells, same restored SHA and fetched payload byte
  counts. Compared multiple quantums, two pack counts, three rotations,
  with no artificial latency and with per-GET delay.
- Four early corruption/refusal and transient-cut shapes, separate measured
  retry work across five sizes, and eight exact large raw/native LZRC
  holdout cases. Corrupt recall left both original stub and sidecar intact.
- Fixed selected source passed five native and three race smoke tests.
  In the independent 15-pack mixed native fixture, requests went 65→20
  at exactly 1,826,972 fetched bytes with identical verified restored files.
- Package vet, single-file standard-library build, and exact patch
  application succeeded. No WAN, remote-provider cost, or full-suite claim.
