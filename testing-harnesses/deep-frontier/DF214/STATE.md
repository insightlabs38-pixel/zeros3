# DF214 state

- Status: DF214_READY. Contributor slot 3; DF215 integrates, qualifies and publishes.
- Owner token: df214-7ee4e9d194c3. Lease RELEASED 2026-12-26T19:57:04Z; renewal stopped.
- Baseline pin: research/next b1a0a2941f4ba044a4c4be6a3da3548758357cfb (DF208_DF209_DF210_DF211_INTEGRATED, all leases released), engine blob 13e90f420eedb4c0e3563f9919cbaf2fcf467ae9.
- Predecessor slot DF210: READY e85f4216, released, integrated at the pin. No recovery needed.
- Candidate: 30afa4d0821c1487be3e1681a4d5254df3d9b1ee, engine blob ffa344e642d1690b465fbb40527792ef6485b889, tests zeros3_df214_test.go f221c02a222f565cf0b92d4b8c534e0ba4f84853. The commit after it changes this file only.
- **Taken:** section 16ze3, route `/_zeros3/v1/dataset`, discovery `dataset` 1, commands `dataset changes|fetch|publish`, error `VersionExpired` (410), testdata/df214. No store feature, format or journal record.
- For the integrator: README, last section.
- Not run, by assignment: fast, authority, any blanket gate. Not regenerated: producer source and sums (TestDF45ProducerIdentity fails until then), test costs (seconds in raw/tests.txt). The source map is regenerated.
- Nothing pending.
