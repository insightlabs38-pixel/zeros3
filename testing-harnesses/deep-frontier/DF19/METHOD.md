# DF19 method

## Workload

`TestDF19Load` (`zeros3_df19_linux_test.go`) serves a private copy of a
built store through the normal signed S3 front door (`httptest` server,
SigV4 on every request) and runs N closed-loop clients for a fixed measured
window after an unmeasured warm-up. Every response is compared byte for byte
with the original object (in memory), so a request that returns any wrong
byte or status counts as a failure. Request classes:

| Class | Request |
| --- | --- |
| r4k / r64k / r1m | one uniformly placed 4 KiB / 64 KiB / 1 MiB range of a large object |
| seq | the next 1 MiB of a large object (each client walks its own cursor) |
| whole | a large object whole (0.08–28 MB, mean ~12 MB) |
| small | a small object whole (a release-tar member, mean ~9.5 KB) |

`mixed` is r4k:4, r64k:3, whole:1, small:2. Key popularity is uniform,
`zipf:1.1` over a seeded shuffle, or `hot` (one key). Options add a PUT /
overwrite / DELETE writer every 25 ms with exact read-back (`puts`), and
page-cache eviction of the store copy before open without warm-up (`cold`).

The development corpus is 26 large objects (three or five releases of
mdn JSON, m4 tar, BusyBox, grep tar, SQLite .so, emoji JSON, RFC text,
Pythia checkpoints: DF12/DF15 pinned fetches) plus 8,579 small objects (every
regular member of three grep and three m4 release tars): 8,605 keys, 309 MB.
Members unchanged across releases share chunks (shared bases); the delta
lane adds base/delta chains and pins. The held-out corpus (`fixtures.tsv`,
two independent acquisitions in opposite order with identical digests) has
the same shape with families never used in development: TypeScript, caniuse
JSON, sed tar, sed tar.xz, libcurl .so, mime-db JSON, and the members of
three sed and three gzip release tars.

## Store forms

`TestDF19Build` writes each corpus once per form; load runs copy it.

| Form | Meaning |
| --- | --- |
| cdc | ingest packs as PUT leaves them (raw records) |
| cdc-z | `repack -compression auto` (DEFLATE records): the maintained form |
| cdc-blk | repack with 32 KiB restartable blocks (B5) |
| delta | DF15/DF16 `delta` lane planned over the whole store (XD frames, pins, CDC) |

## Measurement

Each row records throughput, bytes, process CPU (getrusage), CPU per
request, per-class p50/p95/p99/max, voluntary and involuntary context
switches, allocation, GC cycles, peak heap and RSS (25 ms sampling), peak
goroutines, runtime scheduler latency quantiles, `/proc/self/io` bytes and
read syscalls, chunk-cache hits and misses, store allocation and the exact
engine switches. Client and server share the process, so CPU includes the
client's signing and comparison; both arms carry the same client cost.

`matrix.py` runs every point for each arm in alternating order (ABAB…,
then BA…) under `taskset` on a fixed CPU set with GOMAXPROCS set to its
size, through `run.py`, which records command, environment, revision, the
SHA-256 prefixes of `zeros3.go` and the harness, wall/CPU time, peak RSS and
PASS/FAIL/TIMEOUT for every run (`raw/receipts*.jsonl`).

Stages: (1) profiles on the development store to find the dominant cost;
(2) screening A/B on the development stores, one 10 s window per point;
(3) a frozen candidate, then a confirmation on the held-out stores with two
repetitions per point in opposite arm order.

## Decode microbenchmark

`TestDF19InflateStoreRecords` decodes every DEFLATE record of a store's
packs with the replaced path (one pooled `compress/flate` reader reset per
record, exact length and end checks) and with `inflateExact`, verifying
SHA-256 in both, and reports MB/s (best of three, one pinned core).
