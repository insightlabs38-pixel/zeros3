# DF223 state

- Status: DF220_COMPLETE DF221_COMPLETE DF222_COMPLETE DF223_COMPLETE DF220_DF221_DF222_DF223_INTEGRATED. Published to research/next by fast-forward. Report: README.md.
- Qualification (raw/gate.txt): authority clean (1079 s) on 82ee840a; fast once on 9b506151 failed on TestProbe (DF222's `packages` discovery key read as "pack"), fixed in the test, rerun on 82ee840a and passed, also inside authority.
- Owner token: df223-57753ade6386. Lease RELEASED at publication; renewal stopped.
- Baseline pin: research/next eaaea2a8b29182db693a14507e014b138e35c0a3 (DF216_COMPLETE DF217_COMPLETE DF218_COMPLETE DF219_COMPLETE
  DF216_DF217_DF218_DF219_INTEGRATED, all leases released), engine blob 333791bdbdf441b62a4ef7146493b00e2ccec4fe; tested source f096e86d.
  Its gates (DF219 raw/gate.txt): authority clean 1410 s; fast exit 1, one failure TestDF159Groups (unchanged protection code). Carried, not a clean fast gate.
- Predecessor slot DF219: COMPLETE, released, published at the pin. No recovery needed.
- Integrated by merge, each READY on the pin with its lease released: DF220 686f7295, DF221 c2cc09a0, DF222 c00cdc14.
- Taken by this group: sections 16zf2 (DF221), 16zj7 (DF222), 16zj8 (DF223); 16zt and 16zn extended (DF220); routes /_zeros3/v1/actions, /_zeros3/v1/packages[/...],
  /v2/NAME/referrers/DIGEST; discovery actions 1, packages 1, images 2; commands actions, packages, release; capsule roles image, gocache, packages, actions.
- Costs of the group's 31 new tests added (no entry changed). Source map and producer source regenerated from the combined tree.
- Source: 82ee840a634fd01462f0507af8aafb545572fc82, engine blob ac32978f4668135edb6a7102af576b2c78bcff34; the commit after it holds only STATE, the receipt and the report.
- Supplementary: DF223's done (owner scoping of actions and packages; retention one path); left: DF175's gocache route below an owner's prefix. DF220's done as DF220 reports. No successor is started.
