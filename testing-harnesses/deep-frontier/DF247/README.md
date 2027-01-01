# DF247: typed queries, merges, indexes kept in one decision, workspaces with collections; integration of DF244-DF247

Integrator and publisher of DF244 (typed rows, 16zz6), DF245 (indexes, 16zz7), DF246 (collections in transactions, 16zx); details in their
reports. Pin research/next fb8fe564 (DF240-DF243). Host 4 vCPU, 15 GiB, ext4, Go 1.27.5. Read: 16zj*, 16zx, 16za2, DF239; MonetDB/X100
(batches, selection lists), FoundationDB's online indexes (not readable until complete), DBSP (changes as data). Nothing ported.

## Gap and choice
On the pin a collection's rows could be got by key or range only, a second copy could not be brought back, and captures of an application
with collections could not be forked, applied or reverted. Compared: an SQL grammar (commits to joins and a planner before DF256-259); a
typed expression tree over a source interface; queries inside DF245's index calls (one index, no expression). **Taken: the tree**, with
three sources (typed rows, JSON records with declared fields, rows by an index), one evaluator. Indexes: a root beside the rows in one
decision (DF246), not postings in the rows' map (the contents digest would change).

## What was built
- **Queries** (16zz9, `records query`): and/or/not, comparisons, in, prefix, another field, states; three-valued truth; missing < null < values.
  Order by any fields, ties by key; tokens bound to query, generation and place; count, min, max, exact sums (integers without overflow,
  floats rounded once). Ranges of keys from leading key fields, decoding of only what a row still needs, `max_read`, `explain`.
- **Indexes are never believed**: only one whose source contents equal the generation's is opened (a partial or lagging one is named in
  `why`), each row is read, compared with its posting and judged by the whole expression. Without one the same answer comes by a scan.
- **Transactions** take `typed` (a typed batch), `bring` (a merge) and `indexes`: every named index gets the generation that answers for the new
  rows in the same decision; unique is checked against what is staged; a lagging index catches up in it.
- **Merges** (16zz8, `records merge`): base found by lineage (commitments; equal IDs prove nothing; what cannot be known is refused and can be
  named), rows moved as encoded, conflicts with base, ours and theirs, resolutions by record. Typed: a row with its large values is one
  unit; one side may have changed the schema.
- **Workspaces** (16zj*): collections and their indexes are compared, kept, forked (an index follows its forked source and answers at once),
  applied with row conflicts (`-resolve M=FILE`) and gone back to. Indexes are not merged: they follow. WorkspaceDelete knows collections.
- **Owners**: a collection goes on by increments over the owner's own verified generations (DF239 took whole files only); queries, merges
  and indexes check every ID in a request.

## Integration
One merge with four parents. All three peers had made sparse batches seek and split RecordsCommit: one `recApply` over `recPlan` is left.
Plain batches, and `from` between typed and opaque collections, are refused in transactions as outside. Two fixtures asserted limits that are gone
(DF239Compose: capture diff; DF243Workflow: revert) and now assert the new contract. Source map 145 entries, producer sums regenerated.

## Evidence (raw/)
- lab.txt: 44,204 earthquakes of 2025 (USGS) as typed rows with three indexes, the released command alone: **147 of 147 answers equal to SQLite**,
  rows and order, by index and without, at the head, an older generation, after a transaction, in a workspace, after a merge with 199
  conflicts decided by row, and in a second store filled from one archive.
- timing.txt, in process, warm, medians in ms (A/A of the queries within 20% above 1 ms, up to 2x at 0.3 ms):

| 44,204 rows | rows | by index | typed scan | JSON records, scan | a client that reads all |
|---|---|---|---|---|---|
| magnitude at least 6.5 | 45 | **0.26** | 4.2 | 96 | 138 |
| 20 strongest, in order | 20 | **0.32** | 13 | 199 | 118 |
| one day of a year | 142 | **0.47** | 3.9 | 96 | 117 |
| a third of all | 15380 | (scan chosen) | **8.3** | 143 | 114 |
| four aggregates over all | - | - | **9.8** | 122 | 118 |

  Index and scan meet at 5% of the rows; the first guess (25%) chose wrongly and was replaced after this lab, without a holdout.

| change, 3 indexes | rows alone | one decision | batch, then 3 refreshes |
|---|---|---|---|
| 1 row | 1.4 ms, 10 KB | 5.1 ms, 33 KB | 4.4 ms, 33 KB |
| 20 scattered | 2.3 ms, 148 KB | 8.4 ms, 203 KB | 7.9 ms, 274 KB |
| 1000 scattered | 20 ms, 2.3 MB | 66 ms, 4.0 MB | 65 ms, 4.1 MB |

  The decision buys that nobody sees rows without their index; it is not faster. A fork with three indexes: 13-16 ms, 21 KB. Applying 300 rows: 72-81 ms.
- tests.txt: 122 tests of the changed paths in both modes, race; cuts at every step of a transaction, each copy opened and compared; typed and opaque
  merges, queries and owners' increments against models that share no code with the engine. defects.txt: 32 planted, 32 caught; 8 of them
  were missed when first planted, and the tests were extended (one: an owner's import that names another's chunk, which the engine refused and no test showed). The lab itself found three defects that the tests had not: the query
  command, decoding of typed conflicts by clients, and index definitions without types.

## Negatives and limits
- One source: no joins, groups or computed fields (DF256-259). An order that neither keys nor an index have keeps at most 65,536 rows a page,
  and every page reads again. Queries on JSON records parse a row once for the expression and once for the answer.
- The choice between index and scan is priced for warm local data; remote or cold nodes are not.
- An index made before its collection was forked by `records fork` stays the original's. A merge of two changed schemas is refused.
- `capture send`, `workspace export` and views refuse captures with collections, by name; archives carry them.
- A transaction takes at most 64,512 changes of postings; beyond that the index is left out and refreshed. Shared (read-only) opens look through all
  collections for indexes at each query (11 us each).
- Gates, raw/gate.txt: fast and authority pass on the frozen binary, each in two runs: the first of each failed 10 and 3 tests (and hung in one)
  through the log directory I gave them (path too long for sockets, then a symlink), not through the engine.
