# DF151 state

- Status: ACTIVE. Owner token df151-26d199bda6ac. Lease expires 2026-12-23T13:21:13Z (renewed at checkpoints). Integrator slot 4 of DF148-151.
- Baseline pin: research/next 1fc9e1f78ea8fee80fd1e4dcdf62f056dd8012de (DF144_COMPLETE DF145_COMPLETE DF146_COMPLETE DF147_COMPLETE
  DF144_DF145_DF146_DF147_INTEGRATED, all leases released), tested source e520a421, engine blob de6605d6d733d87d1abbf3f839be305e9b36b86d.
- Recovery: none needed. DF147 is published and released.
- Done (untested checkpoint): sections 15l (view pins, staged export with one syncfs) and 15m (bundles read in place, tar streams,
  GET /_zeros3/v1/snapshot/export) in zeros3.go; `bundle list|extract|cat`, `snapshot export -tar|-endpoint`, `volume export -tar`.
- Next: zeros3_df151_test.go, online and crash checks, held-out measurement, docs; then integrate DF148, DF149, DF150.
