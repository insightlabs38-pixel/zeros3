# DF255 state

- Status: **DF255_COMPLETE**. DF252_COMPLETE DF253_COMPLETE DF254_COMPLETE DF255_COMPLETE DF252_DF253_DF254_DF255_INTEGRATED. Integrator, publisher and sole final qualifier of DF252-DF255.
- Owner token: df255-7737179c39ad. Lease claimed 2027-01-01T12:04:21Z, RELEASED 2027-01-01T19:40:00Z with this commit; no renewal follows.
- Baseline pin: research/next 7498f738db0ae013e84d3e32864b54b44660912d (DF248_COMPLETE DF249_COMPLETE DF250_COMPLETE DF251_COMPLETE
  DF248_DF249_DF250_DF251_INTEGRATED, all leases released), engine blob c6317f4a.
  Gates there (DF251 raw/gate.txt): fast PASS 274 s, authority PASS 1346 s, each on its first run.
- Predecessor slot DF251: DF251_COMPLETE, released. No recovery needed.

## Progress (resumable)
- Integrated: DF253_READY 3fe6b5bc, DF252_READY b79cfe8c, DF254_READY e7adf96b (merge commits, all leases released). Own feature: section 16zz17, zeros3_df255_test.go, labs (tags df255lab, df255ab).
- Done: targeted tests, race, defects, lab, judge, source map, producer sums, costs (raw/). Candidate frozen with this commit: zeros3.go blob 462a6a2a1081b2d4a6efb59c471ce350b54cba07.
- Gates: fast PASS on 1e221a2f; authority FAIL there (a race in the fixture of TestDF228Partition, as old as the pin), repaired, authority PASS in full on 6a92534d. raw/gate.txt.
- Published to research/next by a fast-forward from 7498f738. Nothing is pending.
