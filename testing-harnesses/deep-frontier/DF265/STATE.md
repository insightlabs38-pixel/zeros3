# DF265 state

- Status: ACTIVE. Contributor slot 2 of DF264-DF267; DF267 integrates, qualifies and publishes. Not the final qualifier.
- Owner token: df265-83074e70675d (recovery by DF269's session, the same slot). Claimed 2027-01-02T09:34:22Z, expires 2027-01-02T12:34:22Z. The token before, df265-e89a66623175, expired 2027-01-02T09:22:07Z without renewal; its last push is 623cd015.
- Baseline pin: research/next df9687830115e23c66b70d36935ec02c67afbb3a (DF260_COMPLETE DF261_COMPLETE DF262_COMPLETE DF263_COMPLETE DF260_DF261_DF262_DF263_INTEGRATED,
  all leases released), engine blob 0aea3e26d79dfd120d5dcc56eddc52635883f081. Gates there (DF263 raw/gate.txt): fast clean over two runs of one binary (a shallow clone failed four tests at first), authority PASS 1094 s.
- Predecessor slot DF261: DF261_READY 04b358f7, released, integrated in the pin. No recovery needed.

## Selected scope (section 16zz27; 16zz26, 16zz28, 16zz29 are left to DF264, DF266, DF267)
1. One operator for joins of many inputs at once, a variable after the other, behind GRAPH_TABLE and any SQL of 16zz21: cyclic patterns without the rows between; edges by vertex from 16zz23 or the graph's orders; everything else ordered in memory.
2. Counts, groups and distinct values of joins without listing them: independent parts are counted for themselves and multiplied; groups of 16zz19 take rows with a weight.
3. The choice between this and joins of two, from what graphs and samples say; joins of two stay as the way out when memory is short.
Baseline: the plans of the pin (hash joins, lookups). Invariant: the same bag of rows. Independent: the model of DF263's tests, a brute-force join, DuckDB.

## Progress
- Done: the section, its few lines elsewhere (code/insert.py puts both into another engine), tests, judge, planted defects, lab. Engine blob 52aad35e is frozen for the last run of all of these.
- Next: that run (raw/), the report, READY.
