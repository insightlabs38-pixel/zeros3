# DF244: typed record collections, a schema and its rows under one root (section 16zz6, `zeros3 typed`)

Contributor slot 1 of DF244-DF247; DF247 integrates and runs the gates. Pin research/next fb8fe564. MB = 10^6 bytes. Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5.
Read: 16zz4, 16za, 15n, 16ze2; FoundationDB Record Layer and tuple layer (self-delimiting ordered keys, schema evolution rules), BSON spec, Dremel (why columns
want many rows together), Iceberg (field IDs, initial and write defaults). Nothing of theirs is ported.

## Gap and choice
A collection (DF236) held opaque bytes: no field readable alone, no order of typed keys, nothing to refuse a bad row, a schema only in the application.
Compared: (A) schema and rows in one map under one root; (B) a wrapper that names a committed generation; (C) separate roots tied by a transaction.
**Taken: A.** One rename commits both; export, archives, captures, forks, retention, gc, mend see one root and one map as before. B and C need two roots per batch.

## What was built (exact bytes: the section's comment in zeros3.go; summary in STATE.md)
- **Schema**: stable field IDs never used twice, int32/64, uint32/64, bool, float32/64, text, binary, timestamp (us), decimal(38,s); nullable and optional apart (null is not
  missing); ordered primary key of 1-16 fields. Root version 2 names it by number and SHA-256. Opaque roots and nodes are byte-identical; feature `recordstyped` fences.
- **Rows**: state bitmap, shortest integers, floats as m/10^e where exact. A row over 1 KiB moves its longest text or binary into a record of its own, named by size and digest.
- **Evolution**: add, rename, drop, widen, loosen, defaults, with rows in the same batch. No row is rewritten: it decodes by its writer's schema and resolves by ID.
- **Batches**: put, insert, update, delete, check; conditions on values; expected head and schema. **Reads**: get, projection, ranges and prefixes of key tuples both ways, `next`
  bound to generation and question, diff, part of a large value from the chunks that hold it. HTTP `records/typed/*` (owners too), CLI with exact CSV and JSON lines.
- **Trust**: imports and archives check a typed root whole, or against its parent, before it gets a name (`typedAdmit`); `typed check` does it again.
- Shared path: `RecordsCommit` seeks between far keys instead of reading all rows between: 20 scattered puts in 50k 4.3 -> 2.5 ms, 15000 puts 32.6 -> 34.6 ms (pin alone 31.4-33.5), same contents (raw/ab.txt).

## Results (raw/lab.txt; 26-60 generations each; settled = one generation kept, three online passes)
| | typed | the row as JSON, same key (DF236) | JSON lines file per generation |
|---|---|---|---|
| orders (DF236's, 55k rows): disk / settled MB | **14.3 / 1.46** | 30.1 / 2.03 | 62.6 / 3.81 |
| taxi (104k trips, 20 fields) | **15.3 / 3.13** | 101.8 / 7.80 | 408 / 17.8 |
| OWID CO2, held out (56k rows, 79 fields, half null) | **15.8 / 4.21** | 180 / 16.4 | 812 / 31.8 |
| repo (60 real commits, files as binary) | **99.5 / 43.5** | 132.7 / 52.6 | 148.8 / 51.5 |
| StackExchange, real revisions: beer; computergraphics | 5.65 / 5.64; 15.1 / 9.80 | 5.64 / 5.63; 15.5 / 9.65 | 19.0 / 5.54; 25.4 / **8.78** |
| two fields of every row: taxi, CO2, repo, computergraphics | **25, 7, 1, 2 ms** | 788, 1807, 428, 87 ms | 746, 1708, 550, 80 ms |
| get p50 / p95, whole row: taxi, CO2 | **6 / 13, 13 / 24 us** | 18 / 35, 38 / 57 us | - |
| load of the table: taxi, CO2 | 0.75, 1.15 s | **0.26, 0.49 s** | 0.19, 0.52 s |
| 20 scattered rows: grew, time; taxi | 170 KB, 3.4 ms | 236 KB, 4.1 ms | 11.1 MB, 134 ms |

typed2 is the A/A: equal bytes, most times within 20%. Layout model on real rows (raw/model.txt): bitmap with decimal floats is smallest raw and deflated; columnar groups in 4 KiB leaves gain nothing.

## Negatives and limits
- **Scans of whole columns belong to Parquet**: two columns of 100k trips take 4 ms by 16ze2's selection (256 KB), 170 ms as typed JSON over HTTP; its file is 1.9 MB, the typed load 5.5 MB.
  Typed wins on a row by key (1.2 against 6 ms) and a change of 20 rows (12 against 540 ms). raw/parquet.txt.
- **The sparse price stays**: 20 scattered rows still rewrite 20 leaves (150-188 KB; DF236's file tree overlay 8.6 KB). Smaller rows do not help: a leaf is 4 KiB.
- **Large values apart cost settled bytes**: +10% (beer), +6% (computergraphics), +1% (repo) against rows kept whole (typed-1), for projections 6 to 180 times faster. Prose gains nothing over JSON.
- Loads cost 2-3.5 times opaque JSON in CPU: every value is parsed and checked. Contents depend on the schema each row was written with.
- No filters or expressions (DF247), no indexes (DF245), no nested or list types, no time zone kept, no nanoseconds. Archives list typed rows to old readers as opaque base64.

## Proof
- 11 tests and a fuzz target (raw/tests.txt): a model with its own order and JSON through random batches and schema changes, every generation read again after all of them, a reopen and an import; 51
  refusals; 25 ways a typed map can be wrong, refused by import and check; crash cut; owners, archives, CLI. Normal 50 s, retire-all 5 s, race, fuzz 60 s (150k).
- **Independent codec** `code/ztr.py` (Python, no engine code): 334,437 real rows and every generation of the random collections decoded, coded again byte for byte, equal to the scans (raw/external.txt).
- 28 of 28 planted defects found (raw/defects.txt); the first round found 21, and the tests were made stronger for 6. One needed a better defect: another check hid it.
- Found and fixed here: a schema in JSON lost the highest ID of dropped fields, so loads after such a drop were refused. The pin refuses typed stores and files (raw/compat.txt).
