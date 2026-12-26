# DF198 state

- Status: DF198_READY. Contributor slot 3; DF199 integrates, qualifies and publishes.
- Owner token: df198-dd07afccf994. Lease RELEASED 2026-12-26T00:44:31Z; renewal stopped.
- Baseline pin: research/next 4493ff8df4b14060fd37820a410437efd07f589e (DF192-DF195 complete and integrated, all leases released), engine blob e687561ede6df4cdab74ffe2b3c47e942ab2922c.
- Predecessor slot DF194: READY, released, integrated at the pin. No recovery needed.
- Candidate: 9224bd09ae50b2b918ce7ad5ff6155e681a4f251, engine blob cb503b3a30766a4cfa188b46d0b01a5049741d11, tests zeros3_df198_test.go 6eb5cfdb24ca16df5e36ff8e1cd7a6c9e5f1d247. The commit after it changes this file only.
- Scope done: container images as generations of a file tree, the registry `zeros3 oci serve`, exact blobs from recipes, derived manifests, docs, held-out evidence. README.md, raw/.
- **Taken: section 16zt, route `/_zeros3/v1/images`, discovery `images`, command `oci`.** No store format, feature or root kind. DF196 and DF197 have 16zs, DF199 16zu.
- Missed bounds, reported: exact pulls of superseded releases on a fast link (1.5-2.0 times), cold exact pulls (1.17-1.29), node's store and link, one ingress release, one conversion rate.
- Not run, by assignment: fast, authority, any blanket gate. Not regenerated: source map lines, producer sums, test costs (seconds in raw/tests.txt).
- Known on the pin, repaired by DF196: ListObjectsV2 ignores start-after, so Delta tables cannot be updated (raw/other.txt).
- Nothing pending.
