# DF177 held-out plan, written before any of these files was fetched

Development used SSH and HPC (loghub), GH Archive 2015-01-01-15 and NAB realAWSCloudWatch. Held out (only names, and the length of one, were seen):

| stream | source | time / series |
|---|---|---|
| openstack | loghub OpenStack.tar.gz (zenodo 8196385), files by name, joined | date and time / request ID (`[req-...`), many |
| zookeeper | loghub Zookeeper.tar.gz | date and time / class after `[thread:` |
| health | loghub HealthApp.tar.gz | `20171223-22:15:29:606`, seconds used / component |
| events | data.gharchive.org/2016-06-01-12.json.gz, JSON lines | created_at / actor.login |
| ghcn | NCEI GHCN-Daily by_year/1880.csv.gz, in its own order | second field, a day / station |
| nabmix | NAB realTraffic, realTweets and realAdExchange merged by time, as F49 did | first field / name of the file |
| shuffled | control, constructed: zookeeper's lines in random order (seed 1), so that times help nobody | as zookeeper |

A pattern is written after looking at the first 20 lines and is not changed after the first query. A source above 120 MB is cut at a line there; one that
cannot be had is named, not replaced.

**Queries** (code/lab.py, seed 1770 + number of lines): 6 each of 1% of the time span, one series, one series in 10% of the span, an absent
series; and the export. Reference: a scan of the original file in Python that shares no code with the engine. Arms, rotated: `auto`, `raw`, `deflate`, `get`
(ranged GETs only, F49's client directory in kind), and `dense` (segments by plain GETs, not filtered). Loopback, and a modeled link of 20 ms and 100 Mbit/s.
**Index lab** (code/zz_df177lab_test.go.txt): bytes of blocks read with up to four intervals, with one, and really needed.
**Ingest**: pin's `append`, this build's, `stream append`; batches of 4 KiB (the first 1000) and 256 KiB; first 30 MB; three rounds, rotated; settled size after gc, compact, repack.

Bars:
1. Every answer is exact; `stream verify` and `verify -deep` are clean.
2. Median of fetched bytes (catalog, index, data; `auto` over the link): at most 5% of the stream for series10pct and absent on every stream above 20 MB but `shuffled`.
3. Over the link, `auto` exports in at most half the time of `dense` on every text stream, and is within 10% of the better of raw and deflate in the sum of all medians.
4. On loopback `auto` is within 15% of `raw` in the sum of all medians.
5. Four intervals never read more than one, and less on at least one stream with late lines.
6. Index and catalog: at most 1% of the bytes at 64 KiB blocks. Settled store at most 15% larger than one object from `append`.
7. Server CPU of `stream append` at most 1.15 of `append`'s, written bytes at most 1.05.
8. `shuffled`: time queries may read everything; they must not take more than 1.3 times the dense read's fetched bytes.
Reported without a bar: client CPU, latency of small selections, requests.
