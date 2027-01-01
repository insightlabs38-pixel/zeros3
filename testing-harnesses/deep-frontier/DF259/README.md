# DF259: a part of SQL over collections and tables as they were at one instant (section 16zz21, `zeros3 sql`); integration of DF256-DF259

Integrator and publisher of DF256 (relations: batches, expressions, scans, 16zz18), DF257 (joins, groups, orders that spill, 16zz19), DF258 (samples, facts, orders of joins, 16zz20); details in
their reports. Pin research/next f8d58d95 (DF252-DF255). Host 4 vCPU, 15 GiB, ext4, Go 1.27.5. Read: PostgreSQL's SELECT, X100, DBSP (for later), 16zj, 16zx2, 16zz2-16zz13. Nothing ported.

## Gap and choice
On the pin a question had one collection as its source (16zz9); tables gave files, not rows; nothing joined. Compared for the language: a typed plan in JSON (the peers have those: `relate`, `plan`);
**a documented part of SQL's SELECT that refuses by name and place what it does not know**. For subqueries: one run for every row; **rewriting into joins and groups, or a refusal**. For sources: heads read one after the
other; **one instant, by the capture's way (16zj), pinned until the last row**. For execution: an executor of its own; **the peers' operators, with thin adapters**.

## What was built
- **Text**: joins, derived tables, WITH, subqueries (EXISTS, IN, values, also depending on the row), groups, HAVING, UNION, order, limit, CASE, LIKE, dates and intervals, parameters. The head comment of 16zz21 has the whole and
  the meaning where there was a choice (decimals exact in 38 digits, `/` and AVG float64, NULL greatest, names that fit twice are errors).
- **Cut**: sources without a generation are looked at in one instant; what a transaction changed together is seen together. The head names each with commitment and a digest of all; a request can refuse any other. `FOR SYSTEM_VERSION AS OF`
  puts two generations of one source into one query. A generation that is gone is an error.
- **Rewrites**: conditions go to the sources, common parts of OR come out, EXISTS/IN become semi and anti joins (NOT IN aware of nulls), aggregates that depend on the row become groups; a semi join is done by the one relation it asks, before
  the joins, if that is smaller; such a group is made only of keys that a selective relation beside it has.
- **Answers**: lines as they are made, with an end, without which an answer is known not to be whole; or kept (`-into`): a stage, then one transaction, with cut, query and sources in the note, on request only if no source has
  changed. A query that reads a kept answer says from which cut it is. Owners read and write only their own.

## Integration
- All expressions of 16zz21 are nodes of 16zz18 (two new kinds: LIKE, a function of a row's values); conditions of 16zz19's joins are these, too. Joins of 2-16 relations are ordered by 16zz20's `PlanOrder`, on whose samples the query's own
  conditions are tried. Collections are read by an index or by leaf facts where that is less, else by 16zz18's batches.
- **Found by combining**: scans of collections by 16zz18 did not know 16zz20's facts: 156 of 150,000 rows took 73 ms, now 1.3 ms; `records relate` has them too. -0 sorts before 0 in 16zz19, where SQL has them equal: a key of its own.
- **A flake of the combination's own making was none**: TestDF257Deep asked every random hash seed for the same depth of division; about one run in 100 went on in chunks instead, with the right rows. It asks most runs for it now;
  every check of rows stands.
- Names of DF256 and DF257 met once (`Relation`) and were parted by DF257. All peers' heads are ancestors. code/merge.py merges section by section. Source map 157 entries, producer sums regenerated, costs of the group's new tests added.

## Evidence (raw/)
- **Judged by DuckDB 2.0.1**: TPC-H, all 22 queries, over a store where lineitem, orders and partsupp are Iceberg tables of Parquet files and the rest typed collections: 22 of 22 equal at scale 0.1 and 1 (6.0M lines), and ten
  of the heavier ones at scale 1 also in 16 and 48 MiB of memory. 146 + 23 queries with DuckDB's answers are kept as tests (testdata/df259). Random queries: 12,000 against an interpreter in the tests that shares no operator with the
  engine, each with 256 and with 5 MiB, and 984 joins of 3-5 sources against DuckDB, each with rewrites by cost and forced: no difference left (raw/random.txt).
- Seconds of a new process, scale 1 (raw/tpch.txt); DuckDB reads its own format, warm, in process:

| query | 1 | 3 | 5 | 6 | 9 | 13 | 17 | 18 | 21 | all 22 |
|---|---|---|---|---|---|---|---|---|---|---|
| zeros3 sql | 0.99 | 0.48 | 0.82 | 0.15 | 1.03 | 0.56 | 0.99 | 1.27 | 1.12 | 12.6 |
| DuckDB, 4 threads | 0.087 | 0.037 | 0.036 | 0.009 | 0.075 | 0.092 | 0.023 | 0.060 | 0.051 | 0.82 |

- Ways, 150,000 rows, warm, in process, medians (raw/ways.txt):

| | sql | before |
|---|---|---|
| 156 rows by a condition | 1.4 ms | records query 1.3 |
| 74,712 rows | 98 ms | records query 126 |
| a join of two collections, 74,712 rows | 118 ms | records plan **85** |
| the same, in groups | 87 ms | a client that reads both 1169 |

  First row of 6M after 10 ms (a table alone) and 151 ms (joined to 1.5M); 3.0 to 3.5M rows a second.
- tests.txt: the group's 54 tests and 66 of the paths that the merge changed, in both modes; race of 16. defects.txt: 34 planted, 34 caught; 9 were missed at first, and two of these showed code that did nothing, which is gone. Fuzz of the parser and rewriter.

## Negatives and limits
- **DuckDB is 6 to 43 times faster** (15 over all). Joins and groups are pulled by one goroutine and take rows as bytes; only page decoding is parallel. This is no analytical engine: it asks what the store holds, where it is, at a cut, with exact sums.
- An order of joins by DF258's estimates against a greedy one by guesses (raw/order.txt, one run each): 1.3 to 0.6 s at best, 1.1 to 1.4 at worst, where there is no join; tables have no samples, so their part is still a guess. Groups of asked keys: nothing gained in query 2, half in 17. A join of collections alone is faster by `records plan`.
- The budget is of operators: a process takes 70-180 MiB more for pages being decoded and Go's heap.
- Refused: windows, FULL JOIN, INTERSECT, EXCEPT, GROUPING SETS, recursion, LATERAL, EXISTS or IN below OR, values of subqueries that depend on the row other than one aggregate found by equality. Types: no time of day, intervals or nested columns.
- Collections have no dates: a kept date is a timestamp. LIMIT without ORDER BY gives any rows.
- One store; the instant is that of its roots, and says nothing of two servers.
- Gates, raw/gate.txt: the first fast run failed one test (TestDF229Interrupted, a fixture as old as the pin, which fails there too); repaired, then fast (245 s) and authority (1312 s) pass in full on one binary.
