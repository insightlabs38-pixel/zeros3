# MA159 qualification

- Ten targeted native tests, including current V4 open/model/lazy
  reads, journal hash-chain and contradictory-checkpoint refusal,
  metadata/history/multipart replay, wide-page fallback and
  explicit digest/structure error-order checks.
- Five targeted race checks passed in 3.203 s. Vet, standalone
  build and exact reapply passed. No full-suite or power-loss claim.
- The published-generation source is immutable by the existing
  protocol; this does not change its journal witness, recovery,
  checksums, flags, page encoding or state visibility.
- Selected source SHA-256:
  e8f8f0eef940357e6f33e7c1211a0ae694d05f1554e27419eb57c1e444c70b62.
