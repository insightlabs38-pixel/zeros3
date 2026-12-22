# F49: ordered streams, exact temporal frames and verified selective retrieval

Pin research/next 7d140c33 (DF128-DF131, partially qualified as recorded by F48; see STATE.md). Candidate = pin + patches/0001-0003
(engine blob b04adc63; +381 engine lines in 0001, +604 test lines). Plan and bars frozen in FROZEN.md before any held-out run. One host,
loopback, nothing else running; MB = 10^6 bytes. Held-out inputs are authentic (loghub, elastic nginx logs, NAB telemetry merged by
time); nothing here is a broker, TSDB or query engine, and no broker interoperability is claimed.

**Verdict.** Ordinary objects are adequate once a producer batches about 256 records (11-36 KB per object: settled within 24-41%
of a local log on held-out data). Below that a real gap exists: every durable small batch leaves a permanent object (manifest, namespace row, journal frame),
so a stream acknowledged per record settles at 31-83x its local-log floor and restores with one GET per record. The candidate closes
most of it with one S3-compatible primitive, **append to an object** (PutObject with `x-amz-write-offset-bytes`, the S3 Express One
Zone contract), not a new stream engine or format. Selective reads need no native typed layout: a client block directory over
ordered segments reads the same exact bytes with 0.08-1.7% of the requests. Grouped/hybrid physical layouts help only single-series
reads of multi-series telemetry and lose elsewhere; they stay an application choice. Ship 0001-0003 behind the discovery flag (R8).

## Held-out results (raw/ho/score.txt, medians of 3 rounds; every run exact, verify -deep clean)
| spec, batch | settled MB obj / append / local log | restore obj / append | srv CPU s obj / append | ack p99 ms obj / append |
|---|---|---|---|---|
| logs (67,462 lines, 9.37 MB), 1 | 22.02 / 5.75 (journal 5.03) / 0.70 | 14.3 s, 67,462 GETs / 45 ms, 9 | 24.8 / 30.4 | 2.02 / 2.49 |
| logs, 16 | 2.55 / 1.26 / 0.70 | 1.04 s / 52 ms | 1.79 / 2.13 | 2.39 / 2.88 |
| logs, 256 | 0.87 / 0.73 / 0.70 | 121 ms / 56 ms | 0.18 / 0.38 | 8.7 / 7.5 |
| telemetry (183,905 rows, 7.74 MB), 1 | 66.07 / 14.48 (journal 13.68) / 0.80 | 43.2 s, 183,905 GETs / 47 ms, 3 | 82.5 / 98.7 | 1.60 / 2.05 |
| telemetry, 16 | 4.60 / 1.67 / 0.80 | 2.9 s / 48 ms | 5.66 / 7.46 | 1.85 / 2.66 |
| telemetry, 256 | 1.13 / 0.90 / 0.80 | 238 ms / 48 ms | 0.47 / 0.62 | 3.3 / 3.7 |
H1 (settled, append/obj 0.22-0.26 at 1, 0.36-0.50 at 16), H2 (restore 0.001-0.05x), H3 (CPU 1.19-1.32x, p99 1.21-1.44x), H4, H5 and
A/A (pin vs candidate obj: settled 0-0.4%, CPU 7%) pass as frozen. Selective reads (batch 16, 64 KiB client directory, cold engine):
equal bytes (39.6 / 79.3 MB per mix), requests 309 vs 18,358 and 96 vs 117,801, query p95 1.3-40 ms vs 26-2,578 ms, server CPU
0.15 vs 3.1 s and 0.21 vs 21.2 s. A random 4 KiB range costs more in a large settled segment (p99 1.0 ms vs 0.45 ms): it inflates a
whole compressed record. Overwriting one segment object in place (the plain-S3 pattern, rewrite arm) acks at 6.8-8.5 ms p99 and burns
6-7x obj's CPU.

## What the append costs (measured, the candidate's weak side)
- Journal frames are permanent (~74 B per commit after seal; no journal truncation exists): with per-record commits they are 87-94%
  of the append residue. Settled bytes per record are bounded below by commits, whatever the object layout.
- Transient writes: 2.1-2.7 KB per tiny append (raw/dev/append-amplification.txt): rewriting the open canonical CDC chunk (1.4-2.0 KB)
  and the flat manifest (0.7-0.8 KB, already binary by default). Ingest-time allocation 340 MB (logs) and 1,009 MB (telemetry) at
  batch 1 versus 40 and 133 MB for obj; maintenance reclaims it (settled above), but online debt after one pass was 60 and 724 MB.
  At 256-record batches each append re-chunks the previous last chunk, so CPU is 1.3-2.1x obj. The piece cap (32) is near the optimum
  for flat manifests (16 and 128 cost more); dropping the canonical restart cuts 30-40% but leaves no CDC-canonical boundary (rejected).
- Contract: an append is not an overwrite, so no history version per append (snapshots pin prefixes exactly). An older server ignores
  the header and replaces the object (raw/compat/old-server-ignores-append.txt): clients must see `append_write_offset` in /_zeros3/v1/info.

## Candidate (patches; `git am` on 7d140c33)
0001: offset parse, exact-base commit check (two appends at one offset: one wins, 400 InvalidWriteOffset), `errRootExtends` (commit
without archive; older binaries replay it as a plain PUT root), provisional pieces below 16 KiB rechunked with the last large chunk
(boundaries before the pieces are the ones a single PUT cuts), SHA-256/MD5 continued from a 4096-entry digest-state cache (a miss
rereads the base through the verified path and checks its recorded SHA-256), body checksums verified, manifest served from the write.
0002: 9 tests (exactness and canonical cuts over 220 mixed appends, refusals, race, history, snapshots + gc/compact/repack + reopen,
retention of rolled segments, SIGKILL after manifest publication and after journal sync). 0003: source map, rgProducerSource.
Focused neighbours: 209 pass on candidate vs 202 on pin, 0 fail (raw/tests); race on TestF49 clean. Compat (raw/compat/compat.txt):
the pin binary verifies -deep, serves exactly, settles and imports a bundle of a candidate store.

## Layouts (lab, raw/lab; exact against original-order scans; H6 failed as frozen)
Ordered 64 KiB DEFLATE frames cost 0-19% over one DEFLATE body. Hybrid (time window x 8 series groups) cuts single-series fetched bytes
to 0.10-0.20x on held-out telemetry at 0.95-1.12x stored (bar 1.10 failed on realTraffic, 1.116); series grouping inflates nginx's
2,660 client-IP series to 1.64x; grouping makes 1% time windows 1.3-8.8x dearer (bar failed on HPC, ordered 1.006x hybrid, where late
events make every frame span the window). Typed Parquet (declared time, series, exact value text, zstd) stored 1.03-1.49x ordered.
Order is kept by varint ordinal gaps, never by timestamps.

## Rejected
New stream engine or format (append over ordinary manifests suffices); native typed/grouped layouts (application choice; lose on
time reads and high cardinality); per-record durable commits as a target (journal floor; use batching or a local WAL, as Kafka and
Prometheus do, primary docs read); in-place segment rewrite; non-canonical tail (above); binary manifests as a fix (already default).

## R8 plan and falsifiers
1. Land 0001-0003 (no format change; discovery flag; document no-history appends and the client retry check: after
   InvalidWriteOffset a producer compares HEAD size and the tail range with its body). 2. Cut transient writes: deferred
   canonicalization at roll, or chunk-list pages so a manifest rewrite is O(last page) (needs a format fence; predicted gain at most
   the 0.7-0.8 KB manifest term). 3. Journal compaction for superseded roots (IDEAS). 4. Sealed segments use the existing remote
   tier unchanged; only the hot tail appends (not measured here). Falsifiers: any inexact append, restore or snapshot prefix; append
   CPU above 1.5x obj at batch 16; settled append/obj above 0.75 at batch 16; transient debt that maintenance does not reclaim.
Limits: one host, loopback, small authentic inputs (largest stream 7 MB), no remote provider, no broker client; DF132-DF135 were
active and not used; final DF gates, broad race and full qualify were not run (out of scope).
