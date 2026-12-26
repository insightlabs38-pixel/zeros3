# DF202 state

- Status: DF202_READY. Contributor slot 3; DF203 integrates, qualifies and publishes.
- Owner token: df202-00ef3b4851a8. Lease RELEASED 2026-12-26T04:26:32Z; renewal stopped.
- Baseline pin: research/next 6bd62120a22fe0c636871e68e6c891da6e4f0436 (DF196-DF199 complete and integrated, all leases released), engine blob 70e64a20b2d40d1ffc9bbb1d9b13b62156fa763e.
- Predecessor slot DF198: READY, released, integrated at the pin. No recovery needed.
- Candidate: 111a44e02faa781a776ca3ffa009156b76c8bb57, engine blob d56d18a7476e17ef09f74acf78609bb9514deaf7, tests zeros3_df202_test.go 2448351ad0e04a6943b41c86a32efe2047bd7f5b. The commit after it changes this file only.
- **Taken: section 16zw** (host layer, before section 17; srcmap.py has its row). No store format, feature, route or command.
- For the integrator:
  - New code must not name what package syscall has on Linux only. TestDF202CompilesElsewhere lists it; use hostCall, hostTimes, hostDatasync, hostPunch, hostMadvise, errNoAttr, seekData.
  - stagedTagOf keeps its signature. hostKeepsNames counts what ftLayout and exportStage make: a new kind of entry there must be counted too.
- Not run, by assignment: fast, authority, any blanket gate. Not regenerated: producer sums and digest, test costs (seconds in raw/tests.txt). The source map is regenerated.
- Nothing pending.
