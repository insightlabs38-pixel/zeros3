# DF210 state

- Status: DF210_READY. Contributor slot 3; DF211 integrates, qualifies and publishes.
- Owner token: df210-d69f8fa97aca. Lease RELEASED 2026-12-26T14:29:56Z; renewal stopped.
- Baseline pin: research/next 55807f47aa3369f86c3105ad7f4abd0c76bc0883 (DF204_DF205_DF206_DF207_INTEGRATED, all leases released), engine blob 367e0d4cf7129644c1a54e30b5a637db4be4da66.
- Predecessor slot DF206: READY a628c3e2, released, integrated at the pin. No recovery needed.
- Candidate: adeca4298a0c18949ff5055971a90791a01b9343, engine blob 3f5d2b8cc0acf9f495c3b880000ed85a2b524d87, tests zeros3_df210_test.go 5d7c7d0f3ccdc15d37b833358bd7334b107e77a8. The commit after it changes this file only.
- **Taken:** section 16zz, route `/_zeros3/v1/patch`, headers `X-Zeros3-Patch-Bytes` and `X-Zeros3-Patch`, command `patch`, discovery `patch` 1 and `compose` 4, testdata/df210. No format, feature or journal record.
- For the integrator: README, last section. Merging with DF208 and DF209 conflicts textually in zeros3.go, with one of them also in docs/ZEROS3_PROTOCOL.md; no section number is taken twice.
- Not run, by assignment: fast, authority, any blanket gate. Not regenerated: producer source and sums (TestDF45ProducerIdentity fails until then), test costs (seconds in raw/tests.txt). The source map is regenerated.
- Nothing pending.
