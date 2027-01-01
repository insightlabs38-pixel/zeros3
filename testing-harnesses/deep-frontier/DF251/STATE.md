# DF251 state

- Status: **ACTIVE**. Integrator and publisher of DF248-DF251.
- Owner token: df251-7ff649f71fdb. Lease claimed 2027-01-01T07:01:59Z, renewed 2027-01-01T09:39:49Z, expires 2027-01-01T13:39:49Z.
- Baseline pin: research/next 9df15d5785cf8b538df4eba2d986efd1df62c1fb (DF244_COMPLETE DF245_COMPLETE DF246_COMPLETE DF247_COMPLETE
  DF244_DF245_DF246_DF247_INTEGRATED, all leases released), engine blob 022cfe98.
  Gates there (DF247 raw/gate.txt): fast and authority PASS on the frozen binary, each after a first run that failed through its log directory.
- Predecessor slot DF247: COMPLETE, released. No recovery needed.

## Integration
- All three peers READY, released, on pin 9df15d57, identities checked: DF248 c5b05b6a, DF249 735c655b, DF250 fff00a10. Merged one after the other into DF251's branch
  (trial merges of earlier heads are in its history); sections 16zz10-16zz12 are theirs, with the changes that README names under Integration.
- Handoffs taken: `annRows.open/vector` read vector fields, `nearVectors.price` and `nearGraph.read` by DF250's adapters, tests' costs, source map, producer sums.
  `nearBinary` stays: fields of `binary` with vectors were possible before and go on.
- Lanes, race, fuzz, defects, lab: done (raw/). README and IDEAS written.
- Next: fast, then authority on the frozen candidate (raw/gate.txt), with VALIDATE_LOG_DIR=/tmp/v251, a short real directory; then publication.
