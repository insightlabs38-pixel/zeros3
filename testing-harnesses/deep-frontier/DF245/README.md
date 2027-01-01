# DF245: secondary indexes of record collections, bound to one generation (section 16zz7, `zeros3 records index`)

Contributor slot 2 of DF244-DF247; DF247 integrates and runs the gates. Pin research/next fb8fe564 (DF240-DF243). Source blob
b178d88d, tests 5fe435a0. Host 4 vCPU, 15 GiB, ext4, Go 1.27.5. Not run here: fast, authority.
Read: FoundationDB record layer (index building, expressions), Bender et al. on Be-trees, RocksDB compaction, DF236's lab. Nothing ported.

## Choice
Postings in the source's own map would change its contents digest; a new root kind needs about 20 hooks and a second participant kind for
DF246. Taken: **an index is a derived record collection** whose rows are definition, state and postings. Archives, owners, export, gc,
captures and generation rules take it without a line of their own (tested: archives, owners, export, gc, retention). Its root's note says what it is; ordinary batches on it are refused, and a
generation that an older build writes has no such note and is no index, never a wrong one.

## What was built
- **Definition**: source, format, schema digest, typed fields with direction, included values, unique. Elements are DF244's tuple encoding
  (missing < null < values). Every record has one posting, tuple then key; postings too long for a key (at most 1024) are kept apart.
- **Binding**: state names source generation, commitment and contents digest. It answers only for equal contents (forks, imports too, and
  says so); otherwise an error, or on request an exact scan with the same order and tokens.
- **Build and refresh are one path**: a streamed difference of two source generations (bounded memory, shared subtrees skipped), in steps.
  Unfinished generations are "partial", answer nothing, and say up to which key they cover; the next run goes on there.
- **Runs**: a sparse refresh writes its edits side by side in the same map, merged by size, and folds them into the base when that costs at
  most 1 KiB of leaves per edit.
- **Reads**: equality, range, text prefix, both directions, limit, token bound to definition, query and contents. Each record read is checked
  against its posting. An estimate chooses index or scan, never which records are in the answer.
- **Unique**: IndexCommit checks a batch on the index of the very head it is then conditioned on. `verify` proves an index record by record.
- API (owner prefix included) and CLI: create, refresh, list, show, query, commit, verify, prune.
- RecordsCommit no longer reads every row between two far keys of a batch (DF246 has the same change; take either).

## Results (raw/lab.txt; runs = as shipped, base = every edit into the base; each arm its own store, interleaved; A/A bytes equal)
| index, refresh per generation (median) | runs: bytes, time | base | from the records |
|---|---|---|---|
| orders (55k rows, 20 changed) by customer | 13.6 KB, 1.6 ms | 149 KB, 3.6 ms | 187 ms |
| orders by total_cents | 14.2 KB, 1.6 ms | 233 KB, 4.0 ms | 137 ms |
| files (6.9k, 4 changed) by extension, size | 8.0 KB, 1.1 ms | 20.6 KB, 1.4 ms | 22 ms |
| Debian sid (77k packages, 878 changed a day) by depends | 790 KB, 26 ms | 1812 KB, 35 ms | 740 ms |
| Debian by section and size; by maintainer; by source | 1622, 102, 813 KB | the same | 583-751 ms |

- 1.5 M records: built in 7.8 s, 48 steps, heap at most 165 MB; 20 changed records: refresh 1.4-1.9 ms, 13-18 KB.
- Debian query with records, by section: 1 in 0.06 ms, 1000 in 7 ms, 10000 in 73 ms; a scan 0.49-0.54 s.
- Oracle: SQLite 3.55 gives the same records in the same order and bytes for all 1089 queries (raw/oracle.txt).
- Disk, Debian, settled: source history 27.3 MB; last generation of the four indexes +6.6 MB, all eight generations +20.6 MB.

## Negatives and limits
- Runs gain nothing where a day's edits already fill leaves (three of four Debian indexes): there the cost rule takes the base path.
- First guesses were wrong and were changed after this lab, without a holdout: starting over at 0.5 edits per record cost 1.2 s where going on
  cost 0.45 s (now 1.0, no workload reaches it); scanning from 35% of the records on was too early (now 75%; cold or remote not priced).
- A build of more than 64k records writes its postings twice (runs, then base).
- The lab's settled disk figures for orders and files are not usable: collection had left garbage in the active segment.
- On the pin source and index are two commits. A crash between them leaves the index behind, never wrong. Plain batches can still break Unique.
- A refresh needs the source generation the index was made from; once retention took it, the index is made again. Interruption was tested by
  stopping after steps and reopening, not by killing the process inside one. A refused type blocks the index, by design.

## Proof
10 tests and a fuzz target in both modes with 17 existing tests of the changed paths, race on four, fuzz 30 s (raw/tests.txt). 15 of 15 planted
defects caught (raw/defects.txt); the first run missed two, and the tests were extended.

## For DF247
- Take section 16zz7, the `index`/`over` fields and the guard in RecordsCommit, the note check in RecordBatch.check, recordsForkAs note, ownRecords and owner routes,
  recordsArgs/recordsCaller (runRecords uses them), ftTouched's map kind, source map row. Producer sums and costs are not refreshed.
- **DF246**: in `TransactionRoot.next` of the index root, placed after its source: `idxFollow(head, made[i].reader(s))` gives the batch
  (operations and note) of the index's next generation; TestDF245IndexFormat shows it equal to a refresh. `over` must become recPlan's tree.
- **DF244**: register `idxFormats["typed"]`: part "\x10", count = the root's rows, extract by field ID into the definition's type (so a widened
  float32 keeps its encoding), large fields through src. The fixture format in that test has this shape. Its untyped index collection is version 1.
- **Queries**: IndexFor(id, root) then IndexSelect, or bounds/merge/entry for a plan of your own; compare Def().Schema; say Answers() to the user.
