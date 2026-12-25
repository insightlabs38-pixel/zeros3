# DF190 state

- Status: ACTIVE. Contributor slot 3; DF191 integrates.
- Owner token: df190-b30d82122d83. Lease expires 2026-12-25T15:54:29Z.
- Baseline pin: research/next bf6bbafe2f3f4a64895639abbf55a23ae186c085 (DF184-DF187 complete and integrated, leases released), engine blob 3ffafc0f1eff5536af3eed923a7f96b7bd604fae.
- Predecessor slot DF186: READY, released, integrated at the pin. No recovery needed.
- Scope: packs whose records came coded (native stream of replicate, transfer, replicas, pools, build cache; bundles). The pin takes them for packs that
  maintenance coded: raw records in them stay raw, large DEFLATE records are copied, no reference is ever built.
  Baseline: the same contents arriving raw, on pin and new engine. Invariant: exact bytes, one rewrite per pack, raw arrivals unchanged, no format or feature.
  Compared first: metadata (6% of a settled mixed store, not worth it here), prices per coder of joint rewrites (DF168 idea: larger stores), typed roots (own compaction already).
- Done: engine change (selection online and offline, carry), development runs. Next: offline and bundle CLI runs, tests, planted defects, held-out set, report.
