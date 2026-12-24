# DF174 state

- Status: DF174_READY. Contributor slot 3 of group DF172/DF173/DF174/DF175. DF175 integrates, qualifies and publishes.
- Owner token: df174-716d1df8e3d6. Lease RELEASED 2026-12-24T17:58:44Z; renewal stopped.
- Baseline pin: research/next 11517b73b3262c0389ad43c0fe8b746cecb58ae1 (DF168_COMPLETE DF169_COMPLETE DF170_COMPLETE DF171_COMPLETE
  DF168_DF169_DF170_DF171_INTEGRATED, all leases released), engine blob 2a7608a9575728e0673302e294c4d5ef7aaf299a.
- Predecessor slot DF170: READY 3d50e1ca, lease released, merged in the pin. No recovery was needed.
- Candidate: engine blob 63815259bb2e5c3b947ca0c4c99598a7a71d1762, zeros3_df174_test.go blob d9ca41e25722fa40f86168a729976df9f891e601.

## For the integrator
- Taken: store feature `dflexact`; DEFLATE unit codec 5 with matcher ids family*32+level (0 zlib, 1 Chromium, 2 Go, 3 miniz); bits 5-6 of a skeleton's dynamic block byte; tag `X` before a gzip
  recipe's seek index; bit 2 of the ZIP recipe flag; section number 16d2 (one line added to z4/c1/srcmap.py); field `Zip` of the plan cache's kind N.
- No new flag, option, route or default. Representation kinds are unchanged; a gzip file of several members becomes a kind 14 (ZIP) representation.
- Regenerate after merging: source map (srcmap.py, twice when entries were added) and `ZEROS3_PRODUCER_UPDATE=1 go test -run '^TestDF45ProducerIdentity$' .`.
- Changed existing tests: TestB10SpliceRefusals (two-member gzip is now decoded), TestDF30CanonCache (argument of canonInflate).
- Seconds of the new tests, normal mode: Golden 1.6, Units 5.7, LongSearch 5.3, UnitDamage 0, Store 12.5, ZipPlanCache 0.7, GzipMembers 1.0.
- Nothing pending.
