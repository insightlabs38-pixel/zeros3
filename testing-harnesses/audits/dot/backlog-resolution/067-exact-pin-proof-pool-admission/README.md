# DF87: adaptive shared body proof pool admission for plain pins

Independent native candidate on DF135, `6a8f18084021014b79f5b379c56c77554baa746e`, pristine engine `09f279f0e8ef237400e423185b922abaf96ff9e2`, candidate `196d9b48e195000b6430287c38120e6be8c23a2e`, patch SHA-256 `fc6c9f22ca9fded1ab85569ad2c5700baf6e280ba31dff6d7c1b4430d36cd842`. DF87 proposed shrinking proof pools where little sharing is possible. DF97 already ordered dependency graphs and shared frame programs. This change does not alter that mixed/dependent lane.

When every loaded proof job is a plain pin with known directly named pieces and no bases, build an immutable exact membership census of repeated digests. A single-occurrence piece cannot benefit the shared pool; it is still read freshly, verified and available in the current proof's ordinary context. Repeated pieces retain the existing LRU, expected-length check and proof lifetime. Unknown/mixed/large census or tiny-payload cases keep the untouched incumbent. Bound census allocation by a conservative 96 bytes per input piece row, one eighth of the existing shared pool cap, and require at least 8x that metadata cost in logical payload bytes. This is an optional resource-derived guard, not a limit on store size or proof eligibility. No integrity gate, frame logic, object hash, persisted data, cache lifetime or verification semantics are weakened. Newly resolved state remains correct even if not admitted into the optional census.

## Actual independent native proof panel

Construct real native CAS chunks, successful sync commit roots with exact object hash and native pin records. Unique and shared controls each have 160 actual 256 KiB roots; real structured panel uses all 50 Prometheus Operator CRD files from the exact public unit065 provenance, native CDC chunks, 143 unique pieces. Healthy native reachability scan sees every expected body; four measured native body passes each of two arm-rotated runs, followed by full deep verify (ordinary actual native stores).

| Cohort | Stock retained pool peak | Candidate retained pool peak | Reused digest count |
|---|---:|---:|---:|
| Unique | 33,554,432 B | 0 B | 0 |
| Shared | 22,020,096 B | 1,048,576 B | 16 |
| Structured CRDs | 17,565,639 B | 2,130,918 B | 29 |

These are exact current native pool payload-retention counters, not process RSS. Sixteen shared pieces and 29 real shared pieces still reside in the candidate pool while unique pieces do not. Stock→candidate medians of four unique-body measurements were 53.5→44.9 ms and 57.7→46.7 ms; the shared and structured panels have mixed elapsed results (including a noisy structured run). Overall allocation traffic is slightly lower, not eliminated: the verified input bytes still have to be read. Claim the substantial retained memory reduction and observed unique-body latency, not a universal throughput/RSS improvement.

## Qualification and replay

Five selected existing/direct tests pass normal and actual `ZEROS3_G1_RETIRE_ALL=1`: exact census guard, DF87 body proof equivalence, DF97 shared frame equivalence, dependency order and frame pool. Targeted race-instrumented native unique and shared pin passes passed. Independent actual explicit-pin fixture is run on ordinary native stores (outer-retire harness substitutes deltas for root puts and is intentionally not used for the explicit plain-pin fixture). Both arm logs and deep verify retained. Exact independent replay from pristine source recorded.

Focus test source, patch, exact dataset hash and receipts are beside this report. Test `go test -v -run '^TestBacklogPool67$' zeros3.go zeros3_backlog_pool67_test.go` for native control, set `ZEROS3_POOL67_CORPUS` to the unit065 Prometheus source directory for real structured lane; the root focused suite uses the separately retained admission test and existing DF87/97 tests. No cumulative operation.
