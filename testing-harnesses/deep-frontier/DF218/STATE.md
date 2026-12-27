# DF218 state

- Status: DF218_READY. Contributor slot 3 of group DF216-DF219; DF219 integrates, qualifies and publishes.
- Owner token: df218-fd6a8e06dc05. Lease RELEASED 2026-12-27T01:56Z; renewal stopped.
- Baseline pin: research/next 3d9d7c5f30e5a73841e6654bff88e65ea6563f64 (DF212-DF215 integrated, all leases released), engine blob 57fb5ab3bb14a7bbd6c84ac480afda30296e8156.
- Predecessor slot DF214: READY a364b37e, released, integrated at the pin. No recovery needed.
- Candidate: 08c53d7f351840dcf003b285d2696a0133be5dc4, engine blob 4b4772650cf6614f2b2948bb8a06354a1a1f3769, tests zeros3_df218_test.go 336f63ee0a3db941f6d9199ea018ccbd329aa986. The READY commit changes this file only.
- **Taken:** section 16zj5 (before 16zk), route `/_zeros3/v1/corpus` (and `/show`, `/verify`, `/diff`, `/sample`), discovery `corpus` 1, command `corpus build|show|read|sample|verify|diff`. No store feature, format or journal record.
- **Changed shared code:** DatasetChanges tries a feed by catalog rows first (`dsFeedFast`, `dsWriteFeed`); capture commitments cached by catalog root (`snapFrameSums`, `snapshotCommitment`; captureHas, captureSnapshot, captureStore);
  `dsManifestFiles` 5 000 -> 250; DF213 selections of tables (`selTable`, `tableFiles`, `selSource.mapTable/fileName/wanted`, `resolve`, `has`, `batch`, `project`; `pqMeta.project` renames); DF215's group test
  asserts renamed columns now work; server routing, discovery, command dispatch.
- Owner's supplementary items: renamed columns in DF213 selections, done; DF214 feeds for scattered changes, done, and publication's manifests reduced; publish still lists both versions in full (README).
- For the integrator: generations that runs used should be kept against the tree's retention. Regenerated here: producer source and sums, source map. Not regenerated: test costs (raw/tests.txt).
- Not run, by assignment: fast, authority, any blanket gate. Nothing pending.
