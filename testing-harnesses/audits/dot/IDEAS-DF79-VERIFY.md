# DF79 verification ideas and decision boundaries

- **V79-01, retained repair buffers.** MA1880 keeps the format and reduces
  allocation for short packs. MA1881's postponed XOR did not move normal
  recovery enough. Revisit only with a real repair workload showing XOR
  dominates; no change to checks, publish order, or format.
- **V79-02, parity cohort grouping.** ACOS/DRBoost/LESS motivated LR611.
  Co-expiry grouping can save sidecar bytes but creates dependencies on
  other packs and their fault domains; arrival grouping stranded data
  late in the model. At a future stable deployment trace, first estimate
  observed co-expiry and charge actual retire/rewrite and repair bytes.
  Nothing in this branch opts into cross-pack parity.
- **V79-03, fused parity generation.** MA1882/MA1886 removed a logical
  read pass and ~1 MB allocation, without fewer kernel-accounted
  storage reads. Test under genuine sustained page-cache pressure,
  including mixed foreground traffic, only if parity usage warrants it.
  Current no-selector verdict is limited to workloads studied.
- **V79-04, concurrent deep Verify.** LR612 confirms that process boundary
  matters. Keep separate-process CLI behavior rather than an embedded
  runtime-specific new default. A future embedding controller should
  compare a caller-owned pace/budget against the actual network workload.
- **V79-05, authority-body workers.** MA1887 found isolated wall gains,
  but the scan has its own base/frame working set per worker. Select
  only after whole-operation, retained-memory and foreground controls.
  Reusing a private output buffer (MA1889) does not reuse stale data
  or change the independent context per body.
- **V79-06, sparse representation inventory.** MA1893 flips the join over
  names under a bounded census, then fully validates each selected root.
  A mutable directory census is not a durable exact snapshot. Before
  considering a production change, establish the concurrency/error
  semantics and test both transient publication and dense fallback.
