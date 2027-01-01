# DF258: query plans over record collections, with statistics that belong to one generation

Contributor slot 3 to DF259, which integrates and runs the gates. Pin research/next f8d58d95, engine 462a6a2a. Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5.
Used: DF213 (facts about Parquet chunks), DF245, DF247, DF255 (prices, remote reads) and the source; the abstract of Selective Late Materialization (the page had no more), ARCADE (searched for its optimizer, not read through);
Haas and Stokes on distinct values. The morsel paper and perf-book were not consulted. Nothing ported.

## Gap and choice
One collection a query, no joins; an index chosen by a fixed ratio; a predicate on any other field read every row; fields of an answer decoded for every row that entered a top-k. Compared:
a statistics catalog kept beside the generations (must be invalidated, can lie), exact statistics made at commit (every batch pays), and **statistics named by the digest of what they describe** (taken): a new generation
shares those of the nodes that it did not change, and for the others nothing is known. That is all the invalidation there is.

## What was built (zeros3.go 16zz20; `zeros3 records plan FILE [-explain|-plan]`, `records analyze ID`; POST plan, analyze)
1. **Sample**: up to 96 whole leaves of the map (8 first: a cheap plan needs no more), kept as rows; the expression itself is tried on them, nulls and correlation included; the spread between leaves gives least..likely..greatest.
   Rows of one table are looked up in another by key, so that expressions of two tables are seen together. Counts of earlier runs are used for the same generations.
2. **Facts** of a field per leaf (states, least, greatest), made by scans as they go and where the sample says that they would pay; kept in the plan cache with checksums. Only facts leave out leaves. **`records query` uses them, too.**
3. **Ways**: all, key ranges, facts, index; hash joins (either side, in parts if memory is short), lookups by key, key prefix or index that go on as a hash join if too many rows ask; **each field of the answer read with
   its rows or after the last join, order and limit**, whichever costs less; large remote values asked for together.
4. **Choice**: all orders up to 8 tables, sought for the least, likely and greatest sizes; the plan of least regret. Prices follow what plans take; `"prices":"fixed"` makes plans reproducible. `force` takes any choice away.
5. **Seam for DF256/257/259**: `Store.PlanOrder(inputs, edges, filters, memory, fixed)` takes row counts, somebody's sample and which of its rows a condition selects, and returns the join tree with build sides and estimates.

**Invariant:** the answer is a function of request and generations; no estimate can change it.

## Evidence (raw/; medians of 3 rounds; ms in process)
TPC-H shapes at SF 0.1 and 296,463 taxi trips of January 2024, 21 requests: **21 of 21 answers equal DuckDB 2.0.1**, and every forced way gives the same answer.

| sum over the requests, ms | |
|---|---|
| chosen, once the store has seen the request / the first time | **2226** / 2714 |
| best of the nine ways, in hindsight | 2084 |
| 20 of them (q9 is not in a joinable order): chosen / joined as written, hash, no statistics | **2023** / 3198 |
| early projection, otherwise as chosen | 2894 |

- Controlled sweep (120,000 rows; selectivity 0.01% to 50%, clustered or not, skewed keys, 2.4 KB texts), 24 requests: chosen 277 ms, best of each 256.
- `records query` against the pin, interleaved pin-new-pin, 3 rounds: one day of trips 47-65 to **0.8-1.5**, a rare distance 56-59 to **2.8-4.3**; all rows and by key within noise; the first run of a request, which learns, up to 20 ms slower of 50.
- July 2024 trips: nothing was tuned on them, but their results were seen with January's during the work, so they are no strict holdout. One day 89 first, then 1.4; the others as in January.
- A top 10 with 9 KB texts in remote packs: 0.44 MB and 19 requests, against 13.8 MB and 57-62 with early reading.
- Planning: 0.6 to 7.5 ms with samples there, 4 to 34 ms without. First estimates held the truth in their range for 19 of 21 requests.
- 35 tests of changed paths in normal and retire-all, race, fuzz; 30 of 30 planted defects caught (8 were missed at first and the tests extended).

## Negatives and limits
- **A point lookup over three tables pays 22 ms of planning for 0.2 ms of work the first time.** The estimate misses rare values in clustered columns (q14: 1227 rows, at most 630 expected; one July day: 476 of 447).
- Two first designs were wrong and the lab showed it: distinct values estimated by rows, not leaves, priced lookups by key prefix 100 times too high; time of no operator made prices flip a plan (Q10: 163 to 343 ms). Both are repaired after the fact, on the same requests.
- One thread a query. Inner equijoins only; no groups, spill or cursors (DF257, DF259): memory that is too small costs passes, at most 256, then the request is refused.
- Tables in Parquet are planned through `PlanOrder` only, with a sample that the caller takes; this was tested with samples of collections, not with files. `records query` itself still decodes fields for all that enter its top-k.
- Facts of a node are lost when one of its leaves changes (about 80 leaves). Prices count other load on the host. Leaves of maps are local always, so only large values have a remote price.
