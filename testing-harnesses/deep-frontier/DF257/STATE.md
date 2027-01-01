# DF257 state

- Status: **DF257_ACTIVE**. Contributor slot 2 of DF256-DF259; DF259 integrates, qualifies and publishes. Not the final qualifier.
- Owner token: df257-a1cb21ab5e21. Lease claimed 2027-01-01T19:43:51Z, expires 2027-01-02T00:43:51Z.
- Baseline pin: research/next f8d58d95c803363251259869a1a9f7b46f3cb175 (DF252_COMPLETE DF253_COMPLETE DF254_COMPLETE DF255_COMPLETE
  DF252_DF253_DF254_DF255_INTEGRATED, all leases released), engine blob 462a6a2a. Gates there (DF255 raw/gate.txt): fast PASS 343 s; authority PASS 1399 s on the
  second run, after a race in the fixture of TestDF228Partition was repaired.
- Predecessor slot DF253: DF253_READY 3fe6b5bc, released, integrated in the pin. No recovery needed.

## Selected scope
Relational operators over the batches and expressions of section 16zz9 (tqCol, tqSource, tqNode): hash join that spills partitions, ordered merge join, grouped
aggregates hashed or streaming, distinct, external sort and top-k. One budget of pages and one unlinked spill file per query; a plan in JSON runs them.
