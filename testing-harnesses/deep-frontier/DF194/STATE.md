# DF194 state

- Status: DF194_READY. Contributor slot 3; DF195 integrates, qualifies and publishes.
- Owner token: df194-830e7610bedc. Lease RELEASED 2026-12-25T19:02:30Z; renewal stopped.
- Baseline pin: research/next 63e85fbd472762db6e36385b430047ce032161ed (DF188-DF191 complete and integrated, all leases released; its authority gate had one known failure, TestDF152ArchivePlan, which its own pin
  has too), engine blob 6979dffec88f1e4946e7871ea151e20dbf449f52.
- Predecessor slot DF190: READY, released, integrated at the pin. No recovery needed.
- Candidate: 76e67072ac43e955c0a63e45e6d5242fce421009, engine blob d90cd16dec4eebf62be20c04550482dc3da91578, tests zeros3_df194_test.go c00d745ae47c94e2fe9505ea7687ba0738c2f66e. The commit after it changes this file only.
- Scope done: pack references with an anchor and 8 KiB units (section 4b4), docs, held-out evidence. README.md, raw/.
- **Taken: pack codec 16, store feature `packref3`.** DF193 has codec 17 and `packcode`; both touch the pack codec and feature lists (`checkPackLengths`, `publishCheckedPack`, `joinable`, two lists of known features).
- Missed bounds, reported: maintenance CPU +4.4% (3), median of the first 300 reads of a process (10%).
- Not run, by assignment: fast, authority, any blanket gate. Not regenerated: source map, producer sums, test costs (seconds of the new tests in raw/tests.txt).
- Nothing pending.
