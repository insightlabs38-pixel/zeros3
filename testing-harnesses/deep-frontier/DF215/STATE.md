# DF215 state

- Status: ACTIVE (claimed). Role: integrator of DF212-DF215, sole gate owner.
- Owner token: df215-4e68977e50b3. Lease expires 2026-12-26T21:21:12Z.
- Baseline pin: research/next b1a0a2941f4ba044a4c4be6a3da3548758357cfb (DF208_COMPLETE DF209_COMPLETE DF210_COMPLETE DF211_COMPLETE
  DF208_DF209_DF210_DF211_INTEGRATED, all leases released), engine blob 13e90f420eedb4c0e3563f9919cbaf2fcf467ae9.
- Predecessor slot DF211: COMPLETE, released, published at the pin; its gates were clean. No recovery needed.
- Own slice (client side, no new route, store feature or journal record planned): Apache Iceberg tables as they are written by other engines, whose metadata (v1-v3)
  holds absolute locations: closure, verification, clone to another location by reference, export as one file, also only what a base lacks, import elsewhere.
- Allocated: section 16zj4, command `zeros3 iceberg show|files|verify|clone|export|inspect|import|clean` (`table` is DF212's), tests zeros3_df215_test.go, identifiers `berg*`.
- Done: implementation, tests in both modes, race lane, held-out rounds (raw/held.jsonl).
- Next: planted defects, fuzzing, report; then DF212, DF213, DF214 when READY, group test, gates.
