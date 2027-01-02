# DF264 state

- Status: **DF264_READY**. Contributor slot 1 of DF264-DF267; DF267 integrates, qualifies and publishes. No broad gate was run here (fast and authority are DF267's).
- Owner token: df264-7390639bb45f. Lease claimed 2027-01-02T04:29:49Z, RELEASED 2027-01-02T04:38:39Z with this commit; no renewal follows.
- Baseline pin: research/next df9687830115e23c66b70d36935ec02c67afbb3a (DF260_COMPLETE DF261_COMPLETE DF262_COMPLETE DF263_COMPLETE
  DF260_DF261_DF262_DF263_INTEGRATED, all leases released), engine blob 0aea3e26d79dfd120d5dcc56eddc52635883f081. Gates there: fast PASS over two runs, authority PASS 1094 s (DF263 raw/gate.txt).
- Predecessor slot DF260: DF260_READY c03a797c, released, integrated in the pin. No recovery needed.
- While DF263 was open the section was drafted and measured outside the repository on its merged source, whose engine blob is that of the pin.

## Candidate
- zeros3.go blob 40743d99ad610c1af0ee0726aae7631dd1dad827 (sha256 336b27e3bcf4550085a5a6301827f39de034346955b3904d615e84ce1d05e558), zeros3_df264_test.go blob b4d2ee876a6c884bf2ca360db829d55ec24e9b71, testdata/df264/golden.json (code/golden.py),
  lab zeros3_df264_lab_test.go blob 61e55376 (tag df264lab). Evidence: raw/tests.txt, raw/defects.txt, raw/judge.txt, raw/lab.txt. Nothing of DF264 is pending.

## Interfaces (section 16zz26; names begin with ana or Analytics)
- `Store.Analytics(ctx, AnalyticsRequest, fn(*AnalyticsRun))`: `Each(vertex, TypedValue)` by ID, `Top(k)`, `Outcome`, `Work` (edge visits, edges read, bytes kept, peak). `AnalyticsCreate`, `AnalyticsRefresh`, `AnalyticsVerify`, `AnalyticsList`.
- **Result**: a typed collection (`vertex` uint64, and component, level, distance, rank or value). Its note is `zeros3.analytics/1 ` and JSON: definition by numbers of types, labels and properties, IndexBinding of the source, outcome. `anaParse` reads one, `anaAdmit` checks a root.
- **Is it still right?** `AnalyticsFor(ctx, result, sourceRoot)` opens the generation that holds ("generation", "contents", "unchanged") or gives errAnaStale.
- **DF266**: `anaSame` says from the difference of two generations whether a run read anything that changed; weak components after insertions alone can be joined from the old rows. A maintained result has to give the bits of a run from nothing, or another note.
- **DF265**: `anaRun.lists`, `anaLists.get` and `expand` give lists by vertex number from an index or the graph's keys, kept within a budget; coded ones are sorted, others not.
- **DF267**: SQL joins a result by `r.vertex = v._id` (TestDF264Serve). RDF terms need a graph of 16zz22 to run over.

## At the merge
- The section stands before "17. Lifecycle". Changed elsewhere, a line or a few each: `recDerived` (idxDerived or a result) in forks, transactions, batches and two merges; typed create and `stageRows` (a result takes no batch); recordsCreateAs; `recAdmit`;
  recordsOp, ownRecords, ownerOps, recordsErrorCode, recordsCaller (run is no write), runGraph and its usage, `gtIndexNote`, `gtIndexAt`, discovery (`analytics`: 1).
- `RecordBatch.check`: a batch of an index (not of a client) may have more than recBatchOps operations; without that an adjacency index of 69M edges fails at its last fold (TestDF264Large).
- The source map's row is in srcmap.py. Not regenerated: the map, producer sums, test costs (seconds in raw/tests.txt).
