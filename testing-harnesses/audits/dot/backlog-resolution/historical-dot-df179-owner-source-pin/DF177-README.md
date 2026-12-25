# DF177: ordered streams that can be read by time and series

Baseline research/next 6aa24f04 (engine f08b0fa8). Contributor slot 2; DF179 integrates and qualifies. MB = 10^6 bytes. Host: 4 vCPU, 15 GiB, ext4, loopback, Go 1.27.5.

**Found on the way, and more urgent than the feature: `append` damaged acknowledged data (since DF143, published).** A chunk that began in earlier appends and ended in a body
of the same length got the body's digest. A full default batch of 256 KiB and the longest chunk are the same length. The object cannot be read there, and a restart can cut off everything behind that
record. The pin damaged 1 of 14 held-out stores. Fixed in `appendChunks`; `TestDF177ChunkAsLongAsBody` fails on the pin. The first fix (e3d4d862) was wrong and
was on this branch for some minutes; **331e3daa corrects it: never take one without the other.** Stores that took appends need `verify -deep` (OPERATIONS, "Append workloads").

## The gap (F49, DF113, DF143-147 and the current source)
F49 showed that a block directory over ordered segments reads best, and rejected grouped and typed layouts. But nothing kept such a directory: a consumer of appended logs read everything,
or built, stored, verified and trimmed an index of its own. "Atlas" G4/E1/R8 is in no branch that was read.

## What was built (zeros3.go 16zg; no store format, feature or changed flag)
1. **`zeros3 stream append | read | status | pin | unpin | retain | verify`** over ordinary objects: segments (a stream is their bytes in name order), an index beside each, a catalog.
   A rule (pattern or JSON fields) reads time and series from lines. They select; the order of appending is the only order.
2. **Index**, 64 KiB blocks: SHA-256, *up to four* time intervals (as BRIN's minmax-multi), a Golomb-coded set of series. It follows the bytes, so a crash leaves it short, never
   wrong. Chained to the catalog; a pin's digest proves every byte it covers.
3. **Closing by size alone**: an append names its offset, so nobody can add to a closed segment. Retention commits its start, then deletes; pins hold it.
4. **`GET /_zeros3/v1/ranges`** (discovery `ranges: 1`): up to 1024 ranges of an object in one answer, DEFLATE if asked. `read` chooses by distance; any S3 server works by ranged GETs.

## Held-out results (code/HOLDOUT.md, written before the fetch; raw/heldout-queries.txt; medians of 6)
All 1414 answers equal a separate Python scan. Modeled link, 20 ms and 100 Mbit/s: share of the stream fetched, index included, and time:

| stream | 1% of time | one series | series in 10% | absent series | export: this / plain GETs |
|---|---|---|---|---|---|
| OpenStack, 61 MB, 79 k request IDs | 0.73%, 143 ms | 0.46%, 106 ms | 0.22% | 0.45% | **0.68** / 5.0 s |
| GH Archive, 120 MB of JSON | 0.35%, 142 ms | 0.32%, 110 ms | 0.20% | 0.30% | **1.7** / 9.8 s |
| HealthApp, 24 MB | 0.60%, 137 ms | 7.4%, 319 ms | 0.66% | 0.38% | **0.37** / 1.9 s |
| GHCN 1880, 14 MB, short rows | 2.4%, 152 ms | **21%**, 425 ms | 4.1% | 2.1% | **0.35** / 1.1 s |
| NAB, 7.7 MB | 2.8%, 146 ms | 5.7%, 196 ms | 2.9% | 0.2% | **0.19** / 0.67 s |
| Zookeeper, 10 MB; the same shuffled | 2.9%; 14% | 2.0%; 7.0% | 1.0%; 5.8% | 0.8%; 1.4% | **0.18; 0.22** / 0.9 s |

- **Compression on the link is most of the gain** for exports and wide selections: all queries moved 115 MB instead of 675. On loopback `auto` stays raw.
- **Four intervals instead of one**: 0-3% less read for time windows of held-out streams, 9% for a series and a time in Zookeeper's; up to 32% on development's HPC log. Useful only with late lines, never worse.
- Blocks read are within 0.3% of the stream of those that hold an answer, but for a rare series and a time together in disordered streams (raw/index-lab.txt).

**Bars.** Met: 1-5 and 8. **Missed: 6** on GHCN (index 1.55%, limit 1%; settled +21% at 4 KiB batches and +13% at 256 KiB, limit 15%): 680 stations per block. A smaller set would cost more in blocks read
for nothing. Elsewhere +1 to +14%. **7** met in sum (server CPU +8.5% at 4 KiB, +4% at 256 KiB; writes +2%, +1%), over in single rows of 20 to 50 ms, near the clock's 10 ms step.

## Costs and limits
- The client reads every line: `append` of 30 MB takes 0.40 instead of 0.32 s (JSON 0.43), short rows up to 3.3 times as long; CPU 3.4 times. Memory 41 MB for a read, 69 for an append (`append`: 31).
- On loopback a verified export takes 1.7 to 5 times the time of unverified plain GETs (120 MB: 0.31 against 0.18 s).
- A series that is in every block reads every block; F49's grouped layout would help there and lose elsewhere. Patterns with lazy parts are slow (27 MB/s).
- One writer at a time. The segment that takes appends cannot be dropped before it is full. A line from the future keeps its segment from retention by time.
- The last blocks (up to 128 KiB and a batch) have no digest yet; there the server is believed. The catalog proves bytes, not that the writer indexed honestly: `stream verify` does.
- One host, a modeled link, single runs of exports. Kafka's and Prometheus' block indexes were compared by design only.

## For DF179
Taken: section 16zg, command `stream`, `/_zeros3/v1/ranges`, discovery `ranges`. Changed: `appendChunks` (the fix), `appendClient` (`lines`, `acked`, `cut`). Source map and producer stamp are this engine's alone.
Query results are of engine 2e132e6b, ingest of 331e3daa; later changes are the append fix and atomic counters. Tests, times and lanes: raw/tests.txt; 19 planted defects, all caught: raw/defects.txt.
**No gate was run**, by assignment.
