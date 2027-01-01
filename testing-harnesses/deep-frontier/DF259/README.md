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
@MERGE@

## Evidence (raw/)
- **Judged by DuckDB 2.0.1**: TPC-H, all 22 queries, over a store where lineitem, orders and partsupp are Iceberg tables of Parquet files and the rest typed collections: 22 of 22 equal at scale 0.1 and 1 (6.0M lines), also in
  16 and 48 MiB of memory. 146 + 23 queries with DuckDB's answers are kept as tests (testdata/df259). Random queries: 13,500 against an interpreter in the tests that shares no code with the engine, 984 joins of 3-5 sources against DuckDB, each with
  rewrites by cost and forced, with much and little memory: no difference left.
- Seconds of a new process, scale 1 (raw/tpch.txt); DuckDB reads its own format, warm, in process:
@TPCH@
- Ways, 150,000 rows, warm, in process, medians (raw/ways.txt):
@WAYS@
- tests.txt: @TESTS@. defects.txt: 35 planted, 35 caught; 9 were missed at first, and two of these showed code that did nothing, which is gone. Fuzz of the parser and rewriter.

## Negatives and limits
- **DuckDB is 7 to 45 times faster.** Joins and groups are pulled by one goroutine and take rows as bytes; only page decoding is parallel. This is no analytical engine: it asks what the store holds, where it is, at a cut, with exact sums.
- An order of joins by DF258's estimates against a greedy one by guesses (raw/order.txt): 1.3 to 0.6 s at best, nowhere much worse; tables have no samples, so their part is still a guess. Groups of asked keys: nothing gained in query 2, half in 17.
- The budget is of operators: a process takes 130-180 MiB more for pages being decoded and Go's heap.
- Refused: windows, FULL JOIN, INTERSECT, EXCEPT, GROUPING SETS, recursion, LATERAL, EXISTS or IN below OR, values of subqueries that depend on the row other than one aggregate found by equality. Types: no time of day, intervals or nested columns.
- Collections have no dates: a kept date is a timestamp. LIMIT without ORDER BY gives any rows.
- One store; the instant is that of its roots, and says nothing of two servers.
@GATES@
