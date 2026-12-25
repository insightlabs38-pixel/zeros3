# DF186 state

- Status: DF186_READY. Contributor slot 3 of group DF184/DF185/DF186/DF187. DF187 integrates, qualifies and publishes.
- Owner token: df186-df6abcc62495. Lease RELEASED 2026-12-25T08:10:06Z; renewal stopped.
- Baseline pin: research/next a0aeb32a4681c0bf60b7ec7102d50190fdcaf7b2 (DF180_COMPLETE DF181_COMPLETE DF182_COMPLETE DF183_COMPLETE
  DF180_DF181_DF182_DF183_INTEGRATED, all leases released), engine blob dcbaf79327671f8c20b13daad7812cee6402e692.
- Predecessor slot DF182: READY 43d7e736, lease released, merged in the pin. No recovery was needed.
- Candidate: source commit 1f849206a606c9baa69e7f2f10d96d94edc29f93; zeros3.go f61d9af75873a8f59c0165c34fa35cb228a6bb77, zeros3_df186_test.go afb2694f53308684402eb36c9768b8f9de3fe6b4. What follows it is this directory only.
- Also changed: STATUS.md, S3_COMPAT.md, docs/{ARCHITECTURE,OPERATIONS,ZEROS3_PROTOCOL}.md. No existing test was changed.
- Evidence on that engine: raw/tests.txt, defects.txt, versions.jsonl, the held-out set and half of the first set in fair.jsonl. Of earlier blobs of this branch: small.jsonl, attach.jsonl, the other half of the first set.
- Taken: section 16zn, command budgets, flag -budgets, GET /_zeros3/v1/budgets, S3 code QuotaExceeded (403). No store feature, FORMAT field or magic.
- For the integrator: `Store.slotOwner(bucket, key)` names who a request counts as at the gate, `budgetTable.of` its scope; `reachOpts.content` reports the chunks of every root's content.
  Every new code path that changes a root, history row or upload must call `beginBudget`, plan, and apply under Store.mu, or accounts drift: TestDF186AccountIsTheNamespace compares them with the namespace.
  `slotGate.acquire(ctx)` still works and counts as owner "". `maintRunner.passWith` clears the idle mark after a late prune.
- Not regenerated: source map lines (section 16zn needs one), rgProducerSource; TestDF45ProducerIdentity fails until then. Seconds of the 13 new tests: raw/tests.txt.
- Not run here, by assignment: scripts/validate.sh fast and authority, or any blanket suite.
- Remaining obligations: none.
