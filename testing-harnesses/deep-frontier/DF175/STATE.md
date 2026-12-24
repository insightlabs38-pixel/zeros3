# DF175 state

- Status: DF172_COMPLETE DF173_COMPLETE DF174_COMPLETE DF175_COMPLETE DF172_DF173_DF174_DF175_INTEGRATED. Published to research/next by fast-forward.
- Owner token: df175-a0a2e64519e6. Lease RELEASED at publication, 2026-12-24T19:38:37Z; renewal stopped.
- Baseline pin: research/next 11517b73b3262c0389ad43c0fe8b746cecb58ae1 (DF168_COMPLETE DF169_COMPLETE DF170_COMPLETE DF171_COMPLETE
  DF168_DF169_DF170_DF171_INTEGRATED, all leases released), engine blob 2a7608a9575728e0673302e294c4d5ef7aaf299a.
- Predecessor slot DF171: COMPLETE, released, published at the pin. No recovery needed.
- Merged, each READY on that pin with its lease released: DF172 fd8e63f5, DF173 f415913d, DF174 0cd682f5.
- Source: 65e5e39edf18c78c4b03af551da5ef356d31a6c6, engine blob f08b0fa83e115777a385549fbd483caec238d328; the commit after it holds only this report.
- Gates (raw/gate.txt): fast passed at its second start, after two fixtures of the first were corrected; authority was started once and passed, 0 failing. Both on that commit.
- Taken by this group: sections 16ze (DF172), 4b6 (DF173), 16d2 (DF174), 16zf (DF175); pack codec 15 and store feature packtable (DF173); DEFLATE unit codec 5 and store feature dflexact (DF174); compose version 2, command
  dataset (DF172); command gocache, /_zeros3/v1/gocache, header X-Zeros3-Wire-Mbit (DF175).
- For the next group: 305 of 3352 tests have no recorded cost, 9.1% against fast's limit of 10%. A test that needs packs without a coder must also switch packTables off (dfPackDeflate does).
- Nothing pending.
