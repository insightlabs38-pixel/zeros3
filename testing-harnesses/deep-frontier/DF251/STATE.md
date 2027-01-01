# DF251 state

- Status: **DF251_COMPLETE**; group: DF248_COMPLETE DF249_COMPLETE DF250_COMPLETE DF251_COMPLETE DF248_DF249_DF250_DF251_INTEGRATED. Report: README.md.
- Owner token: df251-7ff649f71fdb. Lease claimed 2027-01-01T07:01:59Z, RELEASED 2027-01-01T10:48:01Z; no renewal follows.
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
- Gates on the frozen candidate 88c85cfd (zeros3.go c6317f4a): fast PASS 274 s, authority PASS 1346 s, each on its first run (raw/gate.txt).
- Nothing is pending. The next group is not started here.
