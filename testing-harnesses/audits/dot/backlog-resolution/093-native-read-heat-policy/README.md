# DF129/DF134: cost-sensitive read heat and materialization economics

Independent owner DF135 `6a8f18084021014b79f5b379c56c77554baa746e` / engine blob `09f279f0e8ef237400e423185b922abaf96ff9e2`. Research experiment, not a native planner integration. The question is whether frequently read expensive canonical archive objects should remain materialized, rather than treating every whole request as a cache miss or recoding everything.

## Actual native first pass

Use three authentic consecutive ZeroS3 Go source revisions and the Go 1.27 native gzip writer. Native ordinary ingest creates three live manifests. The actual archive optimizer chooses canonical representation for all three, then native full placement runs, store closes/reopens and passes deep verification. Measure the actual native uncached whole body reader three times per body with exact SHA-256. Then run controlled hot-set changes over eight epochs, using actual signed loopback GETs, 28 requests per trace; first four epochs favor body 0, next four favor body 2, with sparse other accesses. Compare disabled window cache and 64MiB enabled. The experiment then calls the real native `AuthorityRevert` on each object in fixed order, exact full physical placement, close/reopen, deep verify identical visible objects, and repeat both read traces. All requests return exact original bytes. This is a local owned data fixture, not a claim about production trace distributions.

Native whole uncached median CPU (three repetitions per object):

| Body | Canonical bytes | Native archive CPU | Materialized CPU | Marginal settled allocation in this order | Revert + full placement CPU |
|---|---:|---:|---:|---:|---:|
| 0 | 1,612,805 | 548.1 ms | 3.00 ms | +1,523,712 B | 634.3 ms |
| 1 | 1,630,994 | 573.1 ms | 2.91 ms | +1,544,192 B | 689.9 ms |
| 2 | 1,712,135 | 569.2 ms | 2.86 ms | −139,264 B | 736.4 ms |

Whole-store physical allocation rises 2,650,112→5,578,752 B after all three are materialized. The marginal costs are **order dependent**, particularly the last negative increment because shared canonical components then disappear and pack compaction reclaims them. They are not intrinsic per-content prices. The simple later cost model conservatively clamps negative incremental storage to zero instead of taking credit for the global last-owner effect; a production planner should model shared closure costs.

Actual controlled signed GET process CPU summed over 28 requests:

| Cache | Canonical | Materialized |
|---|---:|---:|
| Disabled | 16.40 s | 69.6 ms |
| 64 MiB | 3.51 s | 76.3 ms |

For this fit workload repeated canonical cache hits reduce total CPU far more than a naive full-replay-per-request estimate, although direct cache-miss penalties remain very large. The first pass logged general cache counters but not the separate whole span-cache counters; the extended pass records both and includes a smaller budget.

The first price model uses a conservative byte-equivalent storage/CPU score, at 1/4/16 KiB per millisecond, four-epoch holding cost, measured marginal storage and materialization/placement CPU. It keeps a decaying demand count, requires two consecutive decisions above threshold, and only admits when past demand justifies the expense. This is a test-only admission-only policy (no automatic re-encoding/demotion; no persistent metadata). At 4 KiB/ms with no cache, archive/always-materialize/adaptive scores of 67.19/14.86/43.02 MB-equivalent favor immediate materialization; with a fit cache they become 14.38/14.89/22.22 MB-equivalent, and the naive adaptive threshold loses even to staying compact. Observed cache behavior matters more than the existence of a hot GET count.

## Extended trace and cache-aware policy

Repeat with a third 2 MiB window budget and actual span-cache instrumentation. Storage marginals replicate exactly (same 1,523,712 / 1,544,192 / −139,264 byte values). Signed traces:

| Cache | Canonical total CPU | Materialized CPU | Whole span hits |
|---|---:|---:|---:|
| Disabled | 18.02 s | 72.2 ms | 0 |
| Tight 2 MiB | 15.41 s | 43.3 ms | 0 |
| Fit 64 MiB | 3.64 s | 54.1 ms | 22/28 |

The fit budget retains 1,212 native span blocks and serves 22 complete whole-span hits. The tight budget does not retain these replay bodies. Two expensive priming replays suffice before repeated requests become cache hits.

A third analysis operates on the actual signed event receipts and measured rewrite/storage costs, no invented read latencies. It excludes the initial two touches per body, requires continued costly misses after priming, and resets the two-epoch admission streak when such misses stop. At 4 KiB/ms:

| Cache | Archive score | All materialized score | Naive adaptive | Persistent post-prime |
|---|---:|---:|---:|---:|
| Off | 73.82 MB-eq | 15.42 MB-eq | 46.86 MB-eq | 46.86 MB-eq |
| Tight | 63.12 MB-eq | 15.30 MB-eq | 40.67 MB-eq | 40.67 MB-eq |
| Fit | 14.93 MB-eq | 15.35 MB-eq | 23.49 MB-eq | 14.93 MB-eq |

Post-prime avoids both unnecessary materializations in the fit lane. Request-count and simple expensive-miss-count admit objects 0 and 2 at epochs 2 and 6; the better policy leaves them compact. With cache off/tight, every adaptive policy still lags offline known-demand materialization because the short trace shifts after four epochs and a rewrite costs substantial work. This does not justify native persistent counters or a default. A production planner needs steady miss-rate evidence and a closure-aware rewrite price, longer-lived heat, and a separate demotion policy. Avoid counting cache hits as repeated expensive replays or replan on every GET.

The replay script's integer microsecond conversion can differ by a few byte-equivalent units from Go logs. Both native passes verify checkpoints, exact body bytes and whole digests after actual owned materialization. Code, raw receipts and model retained; no production or cumulative change. To reproduce, use Go 1.27.0 and the pinned engine; copy test from code, set ZEROS3_HEAT93_ROOT to the corpus parent and run the test function TestBacklogHeat93. Then run price_modes.py from its research workspace with extended-panel.txt under run93/.
