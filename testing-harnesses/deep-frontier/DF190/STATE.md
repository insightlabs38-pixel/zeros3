# DF190 state

- Status: DF190_READY. Contributor slot 3; DF191 integrates, qualifies and publishes.
- Owner token: df190-b30d82122d83. Lease RELEASED 2026-12-25T13:14:03Z; renewal stopped.
- Baseline pin: research/next bf6bbafe2f3f4a64895639abbf55a23ae186c085 (DF184-DF187 complete and integrated, leases released), engine blob 3ffafc0f1eff5536af3eed923a7f96b7bd604fae.
- Predecessor slot DF186: READY, released, integrated at the pin. No recovery needed.
- Candidate: e2fe1fb98747e7537bc5a9ae8f4c279c58c7a7cb, engine blob e07a3f76c8e2ff75a6f9441d115e7d457a74fec7, tests zeros3_df190_test.go c883bcf5f4b4028043a370ae5338343747ea64cb. The commit after it changes this file only.
- Scope done: packs of records that arrived compressed are examined and coded like raw ones, online and offline. Evidence: README.md, raw/.
- Not run, by assignment: fast, authority, any blanket gate. Not regenerated: source map, producer sums, test costs (seconds of the 7 new tests in raw/tests.txt).
- Known on the pin and here: TestDF72ScreenMixtures/1 fails now and then (raw/tests.txt).
- Nothing pending.
