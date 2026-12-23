# MA11: sort visible bucket snapshots outside Store.mu

**Accepted independent native patch, no cumulative merge.** Exact owner DF135 pin `6a8f18084021014b79f5b379c56c77554baa746e` (`zeros3.go` blob `09f279f0e8ef237400e423185b922abaf96ff9e2`). Patch changes only `Store.ListBuckets`: capture every bucket's immutable name and creation timestamp by value under the existing mutex, unlock, then sort that private slice with the unchanged comparison. No pointers into the mutable map escape, no count field is read or copied, no change to namespace snapshot time, ordering, journal or XML. A concurrent deletion or creation may occur after the capture, just as it could after the old function returned; the snapshot still represents a single exact instant. The old global mutex no longer covers the O(n log n) sorting step.

## Independent evidence

Actual native durable stores contain 32, 1,024 or 8,192 buckets created via the native journal and closed/reopened before testing. All four arm-rotated processes (stock/candidate/candidate/stock), three measured rounds per size, run two signed native HTTP ListBuckets streams (30 operations each, nominal 30ms pace), 200 signed GETs and 200 signed HEADs at 4ms pace, and 40 signed PUTs at 20ms pace on an unrelated stable object. All XML results have the expected count, strictly sorted names and nonempty creation timestamps; all GETs return exact owned content and signed PUTs succeed.

Thirty additional direct exact captures per size separately time the value copy and identical stock sort; their output must equal `s.ListBuckets()`. At 8,192 rows, median copy costs 0.31–0.75 ms while median sort costs 1.85–2.18 ms (four processes). The production candidate removes that measured sort from the critical section. At 32 rows it removes roughly 3 µs; no change to total required sort work.

The following is the median of each round's signed p99 or p95 across the two process runs per arm, not a pooled percentile. Each observation includes native HTTP, authentication, encoding, scheduling and GC, so distinguish direct mutex scope from variable whole-service timings.

| Buckets | Metric | Stock (ms) | Candidate (ms) |
|---:|---|---:|---:|
| 32 | PUT p99 | 1.85 | 1.85 |
| 32 | GET p99 | 1.99 | 1.77 |
| 32 | LIST p95 | 0.63 | 0.95 |
| 1,024 | PUT p99 | 11.46 | 6.58 |
| 1,024 | GET p99 | 9.55 | 8.90 |
| 1,024 | LIST p95 | 6.16 | 6.41 |
| 8,192 | PUT p99 | 69.37 | 34.25 |
| 8,192 | GET p99 | 65.19 | 31.57 |
| 8,192 | HEAD p99 | 38.04 | 31.41 |
| 8,192 | LIST p95 | 22.31 | 20.63 |

The large-bucket writer/read tail signal supports retaining the narrower critical section. Small-list latency is variable (LIST p95 worsens in this panel and some HEAD/GET percentiles regress at 1,024), so it does not establish a universal HTTP latency improvement. Correct immutable snapshot scope and removal of unrelated work from the mutex are independently established.

## Qualification

The new native mutation test concurrently creates and deletes an ordinary transient bucket 80 times while ListBuckets checks that all 64 durable stable rows remain identical, the only variable row is a complete valid transient entry, and the result is lexically ordered. Stock and candidate both pass in normal and actual `ZEROS3_G1_RETIRE_ALL=1` mode, including complete signed workload and restart checks. Candidate concurrency test passes the race detector. The first derived identity build tried the entire DF45 test file but omitted unrelated DF24 test dependencies; the failure is retained. Exact standalone DF45 identity computation (the same generator and assertions, with unrelated fixture tests omitted) is rerun against the derived candidate.

Code-only blob `ecc2acfb3a49c89776197538a2aa6464671d6386`; separately derived map/producer blob `ac583e607c24c16031cb510d5ea2d19f4c86f220`. Use `changes.patch` independently; the derived patch is for the exact owner revision or regenerate those metadata on a later owner. No other native patch included.

Standalone DF45 producer identity update and compiled verification both pass on the derived exact engine. Patch SHA-256 `e1f08e849bfb91c32425f20669bc2e700590f8af40dfff46ee0084699db087a2`; derived metadata patch SHA-256 `b665bdc28c7f13f13e9a6b1f5cdb21f268fa31a3aedc588bc0d22947c6cae6ec`. All raw exit receipts retained.

Reproduce with Go 1.27.0 and exact stock or patched `zeros3.go`. Copy the two test files from `code/` and run:

```sh
go test -c -o /tmp/list89.test zeros3.go zeros3_backlog_list89_test.go zeros3_backlog_identity_test.go
GOMAXPROCS=2 /tmp/list89.test -test.v -test.run '^TestBacklogList89(Mutation)?$'
ZEROS3_G1_RETIRE_ALL=1 GOMAXPROCS=2 /tmp/list89.test -test.v -test.run '^TestBacklogList89(Mutation)?$'
go test -race -run '^TestBacklogList89Mutation$' zeros3.go zeros3_backlog_list89_test.go
go test -run '^TestDF45ProducerIdentity$' zeros3.go zeros3_backlog_identity_test.go
```
