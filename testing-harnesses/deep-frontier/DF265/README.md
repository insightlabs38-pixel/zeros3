# DF265: joins of many inputs at once (section 16zz27, `zeros3 sql`)

Contributor slot 2 of DF264-DF267; DF267 integrates and runs the gates. Pin research/next df968783 (DF260-DF263). Engine blob 52aad35e. Host 4 vCPU, 15 GiB, Go 1.27.5.
**Two sessions.** The first built section, tests, judge, defects and lab and froze the code at 623cd015; its lease ran out at 09:22Z with no receipts pushed. The second (DF269's, the same slot) changed no code,
ran everything below on that blob and wrote this report from source and receipts.

## Gap and choice
A pattern with a circle was made by joins of two, which make every pair of edges that meet and throw most away. Taken: **a variable after the other over all inputs** (worst-case optimal joins; Ngo and others 2012, Leapfrog Triejoin 2014),
with lists tried from the cheapest one and marks for lists that stay, not leapfrog's search in all. Joins of two stay beside it as plan and as way out.

## What was built
- **One operator** behind GRAPH_TABLE and any SQL of 16zz21: edges by vertex from an adjacency index (16zz23) or the graph's own orders, everything else read once and ordered in memory; comparisons between variables.
- **Counts without listing**: independent parts are counted for themselves and multiplied, and kept for values that come again; groups and distinct of 16zz19 take rows with a weight.
- **Choice** by estimates from samples of the graph; joins of two where they have less on the way, for patterns without a circle whose rows are listed, and where memory is short.

## Results (raw/lab.txt: one process, in turns, medians of 3 to 5; A/A within 5%, the smallest query 20%)
| ms: joins of two, chosen | wiki-Vote, 104k edges | soc-Epinions1, 509k edges |
|---|---|---|
| triangles, counted | 600, **68** | 5153, **508** |
| triangles, listed (0.75M, 3.6M rows) | 681, **166** | 5842, **858** |
| circles of 3, counted | 542, **64** | 5249, **633** |
| cliques of 4, counted | 2548, **242** | more than 15 s, **1511** |
| chains of 2, counted | 228, **28** | 1979, **292** |
| triangles of one vertex | 58, **28** | 203, **44** |

Memory of these queries at most 31 MB (cliques by joins of two: 248 MB on the smaller graph).

## Proof (raw/)
- DuckDB: 29 random questions, 6,072 rows, no difference; 13 more it gave up after 2 s, so those are not compared. 43 tests in both modes, among them DF259's model with a brute-force join; race; 44 of 44 planted defects.

## Negatives and limits
- Inputs that are not edges by vertex must fit into the query's memory; otherwise joins of two do it. No outer joins, no equalities of floats or expressions.
- Comments in the section cite raw/kernel.txt (leapfrog's search 8 to 23 times as long) and raw/choice.txt (ns per row): these receipts were lost with the first session and **were not made again**. The costs only steer the choice, never the rows.
- Both lab graphs are social networks with hubs; adjacency indexes and remote stores are in tests, not in this lab.

## For DF267
`code/insert.py PIN OURS THEIRS OUT` puts the section and its few lines elsewhere into another engine. zeros3_df259_test.go has the model's "meet". Producer sums, source map and costs are not refreshed; seconds are in raw/tests.txt.
