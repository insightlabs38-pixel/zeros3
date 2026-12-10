# F27 consolidation roadmap

Ranked by expected value over cost. "Measured" means an F27 run at 097a411a; "observed" means read in code or tests
and not measured; "modeled" means computed from measured parts. Paired-DF means a DF can run it as incumbent vs
candidate on the same binary or one patch apart.

| # | Idea | Where | Evidence | Status | Next step |
|---|---|---|---|---|---|
| R1 | Decide the txn writer: qualify it or keep it marked experimental. Today it is a second durability protocol that only DF56's subset covers. | section 4e (zeros3.go 15756-16100), `Journal.publishUnit`, `enableTxnPublication`, shared-open redo dry run | Measured: 0.60-0.79x device bytes, 0.32-0.57x writes, 0.84-0.86x p50 on small objects; +1.7-7.0% footprint until repack. Observed: 11 of 390 regression tests fail under txn; read-only tools refuse during normal live writing, not only after a crash. | Distinct regime, not qualified | Paired DF: txn-aware expectations for P1C/FB-01R/P3, root-qualify with `ZEROS3_PUBLICATION=txn`, fix or document the live read-only refusal, measure dead-unit bytes after repack, add the retire command (DF56 D56-U), then decide the default. |
| R2 | Stop creating J2 journals; keep the reader. | `ZEROS3_JOURNAL_FORMAT` at 20125 and 25065, grouped journal writer | Measured: on small objects equal or worse than J1 on bytes, writes and p50, 2.7-3.5x journal bytes per object, +2.4-10.7% footprint. Not "dominated" under the frozen D1 rule only because of a 0.02% byte difference on 2 MiB objects. Observed: J1-only fail-closed tests (unknown record type, torn frame) pass trivially on J2. | Strong candidate, needs a compat decision | First add J2 versions of the two fail-closed tests. Then a compat decision: refuse `j2` for new stores, keep open/migrate. |
| R3 | Make writer-mode composition explicit. | open at 20342, `txnOn`, `pubAblate.serialCommit` | Observed: txn silently off on J2 or loose stores, and under `PUB_ABLATE=serialcommit`; writer mode is per process while the fence is per store. | P2 covers the open-time report | Merge P2; record the effective writer mode in `zeros3 stats` and `doctor`. |
| R4 | One root-identity codec for journal, namespace checkpoint and manifest. | `appendJournalBinRoot`, `nsParseUUID`/`nsParseETag`, `encodeBinaryManifest` | Measured encoder output: manifest identity text 159 of 282 B; modeled saving about 94 B per object (0.9% of c1 footprint). F25B measured a ZMF3 prototype at -1.0 to -6.3% physical. | Observed duplication, modeled value | Paired DF with a format feature string: ZMF3 built on the journal primitives, version elided when equal to the UUID, binary timestamp. |
| R5 | Merge P1, P2, P3. | see README | P1 no behavior change; P2 and P3 have failing-on-pin tests. Qualification in STATE.md. | Prototype patches | Review; apply together with one `go generate`. |
| R6 | One source of truth for pack and segment accounting. | `packUsagesForState`, `usagesFromCounts`, `fillSegmentSummary`, `segMgr.activeBytes` | Observed: two usage builders; owner and read-only openers kept different open-segment counts (P3 found negative stats). | Partly fixed by P3 | Fold `usagesFromCounts` into one builder fed by counts. |
| R7 | Restrict the producer closure's mutator index to code that can run. | `df45Analyze` (zeros3_df45_test.go:420-480), `dwDcoreEnvelopeSize`, `dwDcoreProgram` | Measured: deleting these two unreachable functions changes the O/P producer digests. Observed cause: the index of package-variable mutators is whole-file and flow-insensitive; `dwDcoreEnvelopeSize` passes `&dwDcore_flatePool` (a variable the O/P producers use), which counts as a mutation, so it joins the closure and pulls in its callee `dwDcoreProgram`. Sound but imprecise: any edit to an unreachable function that touches shared pools moves cache identity. | Explained, not fixed | Intersect the mutator and field-store indexes with production reachability (code/inv computes it), or treat `sync.Pool` as state-free. |
| R8 | One memory budget for the 8 caches. | `ZEROS3_*_CACHE_MIB`, plan cache budget | Observed only. | Idea | Census of resident bytes per cache under a mixed workload first; no value claimed. |
| R9 | Test or remove the 6 knobs no test or harness sets. | raw/settings.tsv | Observed. | Hygiene | One test each or removal with a compat note. |
| R10 | Share the DEFLATE writer pools (F12-007, still open). | `xdFlatePools`, `dwDcore_flatePool`, `dwDcore_fastPool`, `ncDcore_flatePool` | Observed. Changing dwDcore code moves the O/P producer digests (cached plans dropped once). | Low value | Bundle with the next intended O/P producer change. |

## Negative and low-value results
- N1. Removing the representation stack for speed: no. It is 40% of main-package text but runs 0-2% of its statements
  by default; per perf-book 11-9 cold code is not the cost. Its cost is qualification time (F26: authority-race is 81%
  of the qualification wall) and binary size, which this audit did not price.
- N2. Dead-code deletion is not a consolidation lever: 0.6% of the file. Static reachability is 97% because the CLI
  reaches everything; weight is in modes and duplicated protocols, not orphans.
- N3. Removing `INGEST_ABLATE` and `PUB_ABLATE`: no. They are measurement instruments that DF20, DF59 and DF60 use.
- N4. Loose small-object storage as a write mode: dominated on writes (2.3-4.0x device bytes, 2.4-3.8x p50). Its 0.7-1.4%
  smaller footprint does not justify a writer; keep it as the reader, the test layout and the compatibility path.
- N5. The frozen D1 rule had no noise margin, so J2 escaped "dominated" on a 0.02% difference. Next time freeze a
  margin tied to the run-to-run range.
