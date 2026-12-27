# DF235 state

- Status: COMPLETE. Integrator/publisher of DF232-DF235 (DF232, DF233, DF234 contributors); sole gate owner.
- Owner token: df235-403748c43eeb. Lease claimed 2026-12-27T13:12:25Z, released at publication.
- Baseline pin: research/next 7db1c913ced50870e3048604b6803d92802b3aa4 (DF228_COMPLETE DF229_COMPLETE DF230_COMPLETE DF231_COMPLETE
  DF228_DF229_DF230_DF231_INTEGRATED, all leases released; FF from b6d507fd). Tested source 9f5c2e63, engine blob
  e68faa8b5e37c816c6b4fdae4d019df7b51361c5. Gates there (DF231 raw/gate.txt): fast PASS 201 s (run 2), then authority PASS 1020 s.
- Predecessor slot DF231: COMPLETE, released, published at the pin. No recovery needed.
- Cost map (pin, probe): an archive of every root plus the bucket's scope, imported into a fresh store, brings content and versions back
  exactly but not versioning, lifecycle rules, empty buckets, owners' attachment (detached: new store ID), tier policy or protection;
  domains (DF156) bring all of it at their generation, but only for stores in domain mode without a remote. Nothing says, before or after a
  restore, which retained roots and which settings an independent copy covers; a restored store can behave differently without a word.
- Compared: (a) recovery plans (audit, portable plan, driven restore, check); (b) a whole-store archive kind with settings (DF234's
  archives); (c) reading one bucket out of a domain generation (DF191 rejected; DF233's repair). Selected (a).
- Selected scope (section 16zr2, `zeros3 recovery plan|run|check`, GET /_zeros3/v1/recovery): a plan is a portable, self-checking file of a
  store's retained roots (snapshots, volume and tree generations, bucket histories, with commitments), its operational settings (buckets
  with created instants, versioning, lifecycle, owners, tier policy, protection class) and which given archives or domain generation cover
  each. run restores into a fresh directory from those sources, applies settings that a source lacks, re-homes attached owners, checks
  everything against the plan, and only then renames the staging directory; check compares any store with a plan. Invariant: a restore
  that the plan calls complete has every planned root at its commitment and every setting equal, or the differences are listed.
- Seam: DF234's archive settings, if present, come with the import and must equal the plan (a difference is reported, not chosen); DF232
  protection classes and DF233 repair state go into the plan's protection part at integration.
- Own slice done: 16zr2 recovery plans; tests TestDF235Recovery{Archive,Domains,Follower}, lab raw/lab.txt, defects raw/defects.txt (9/9).
- Integrated: DF234_READY dc19df41, DF232_READY b27dfd8d, DF233_READY d8903dc9 (on the pin, released, identity clean); TestDF235GroupLifecycle.
  Regenerated once: source map (16j5, 15n3, 16zr2), producer source, 24 test costs. README "Integration", "Supplementary outcomes".
- Gates on candidate 7151b02b205bc14b475c1939d3396ba15f878628 (zeros3.go 1baf52ab, raw/gate.txt): fast PASS 569 s, then authority PASS 2325 s, 0 failing; slower than DF231's on
  this host, pin and candidate alike (A/B in raw/gate.txt).
- Published on research/next by fast-forward: DF232_COMPLETE DF233_COMPLETE DF234_COMPLETE DF235_COMPLETE DF232_DF233_DF234_DF235_INTEGRATED.
  The publication commit changes only DF235's records. Next group not started here. Remaining obligations: none.
