# DF206 state

- Status: DF206_READY. Contributor slot 3; DF207 integrates, qualifies and publishes.
- Owner token: df206-8819cafdeb55. Lease RELEASED 2026-12-26T09:15:56Z; renewal stopped.
- Baseline pin: research/next ae0cc03af3cb84f90287afda880d2e6692c42d1b (DF200-DF203 complete and integrated, all leases released), engine blob 9cb43f3406708eaf6931edd6bacb4a437a1b434d.
- Predecessor slot DF202: READY 03f9ec7e, released, integrated at the pin. No recovery needed.
- Candidate: 0757c96fdf74d078c8d1520ba8ab24360363422a, engine blob ace57402e7e3d34c77ef3a68d16b6b5bd411cf95, tests zeros3_df206_test.go a60e3364afa96b475d4688539c7fbaca40ba2b5f. The commit after it changes this file only.
- **Taken:** section 16zx3, route `/_zeros3/v1/stage`, command `stage`, discovery `stage` 1, UUIDs of version 8 with `7a337374`, buckets `stage-UUID`. No format, feature or journal record.
- For the integrator: README, last section. `stageDecidable` refuses what DF204's record may be able to decide.
- Not run, by assignment: fast, authority, any blanket gate. Not regenerated: producer source and sums (TestDF45ProducerIdentity fails until then), test costs (seconds in raw/tests.txt). The source map is regenerated.
- Nothing pending.
