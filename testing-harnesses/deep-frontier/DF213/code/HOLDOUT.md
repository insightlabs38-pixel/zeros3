# Held-out plan, written and committed before any of these files was fetched (only names and sizes were listed)

Development used NYC TLC green 2023 and yellow 2023-01/02, and NOAA GHCN by year 1880-1915.

| table | source | what is unlike development |
|---|---|---|
| btc | s3://aws-public-blockchain/v1.0/btc/transactions/, date=2011-03-01 to 2011-04-30 (61 files) | Spark, nested lists, hashes that are all different, Hive partitions by date |
| fhv | NYC TLC fhv_tripdata_2022-01 to 06 | mostly nulls, base numbers as text |
| wiki | huggingface wikimedia/wikipedia 20231101.simple (one file) | long text, small row groups |

Queries come from held.py, not from looking: per table three lookups of one value of a column with many different values (the value of a random row, seed 213), one lookup of a value
that is not there, a window of 2% of the time or key range, the rows above the 99.99th percentile of a number, and all above its median (control).
Three rounds, arms in turn: the reader (DuckDB 2.0.1) alone on the pin twice (A/A), alone on the new build, and with a selection: first (no facts), again (facts there), by footer statistics.
Then lab.py check with 100 random conditions per table and per rewrite of the tables by variants.py, seed 2130.

## Expectations
1. No condition gives another answer than the files themselves (all of them; one failure is a failure).
2. Lookups with facts: the server sends at most 0.15 of what the reader alone gets, in at most 0.6 of its time, on btc.
3. Lookups and windows keep at most 1.1 times the row groups that have a matching row, plus 1% of all.
4. The first opening with its query takes at most 2 times the reader alone, in the median over queries of btc and fhv.
5. Facts take at most 5% of the stored bytes of the column chunks they are about.
6. The control with facts takes at most 1.1 times the reader alone.
