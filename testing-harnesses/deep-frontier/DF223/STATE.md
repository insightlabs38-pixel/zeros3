# DF223 state

- Status: ACTIVE. Role: integrator of DF220-DF223, sole gate owner and publisher. Report: README.md.
- Owner token: df223-57753ade6386. Lease expires 2026-12-27T08:42:07Z.
- Baseline pin: research/next eaaea2a8b29182db693a14507e014b138e35c0a3 (DF216_COMPLETE DF217_COMPLETE DF218_COMPLETE DF219_COMPLETE
  DF216_DF217_DF218_DF219_INTEGRATED, all leases released), engine blob 333791bdbdf441b62a4ef7146493b00e2ccec4fe; tested source f096e86d.
  Its gates (DF219 raw/gate.txt): authority clean 1410 s; fast exit 1, one failure TestDF159Groups (unchanged protection code). Carried, not a clean fast gate.
- Predecessor slot DF219: COMPLETE, released, published at the pin. No recovery needed.
- Integrated by merge, each READY on the pin with its lease released: DF220 686f7295, DF221 c2cc09a0, DF222 c00cdc14.
- Taken by this group: sections 16zf2 (DF221), 16zj7 (DF222), 16zj8 (DF223); 16zt and 16zn extended (DF220); routes /_zeros3/v1/actions, /_zeros3/v1/packages[/...],
  /v2/NAME/referrers/DIGEST; discovery actions 1, packages 1, images 2; commands actions, packages, release; capsule roles image, gocache, packages, actions.
- Costs of the group's 31 new tests added (no entry changed). Source map and producer source regenerated from the combined tree.
- Next: freeze the candidate (commit after this STATE), scripts/validate.sh fast, then authority, once each; then publish.
