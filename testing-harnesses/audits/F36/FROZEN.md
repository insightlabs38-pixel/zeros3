# F36 frozen rules

Committed before any scored run. Screening used seed 7 only (edit, append,
churn, immutable, fanout, small); seed 7 is excluded from every scored claim.

## Engine and lab

- Engine: research/next `619728c81` (read-only). Lab hooks: `patches/lab-hooks.patch`
  (inert unless the lab sets `f36RemotePolicy` / `f36OffloadOverride`), harness
  `code/zeros3_f36lab_test.go` (build tag `f36lab`), drivers `code/*.py`.
- Backend for lifecycle runs: in-process ZeroS3 S3 endpoint (category 3, simulated).
  Requests and bytes are counted at the endpoint. Category 1 (real object storage)
  is limited to anonymous read-only requests against public buckets; category 2
  is the DF80 netproxy on loopback. No result moves between categories.
- One step is one virtual week: pack mtimes are set to step weeks, the store is
  closed and reopened before each step (no page, handle or usage state carries
  over), and maintenance converges with placement after each write burst
  (`seals` bursts per step, emulating hourly passes) and after retention.
  Tier policy: current and history cold (everything offloads). Remote grace 0
  (collect in the same pass). Disk cache off. DF72 raw recompression off in
  every arm (it is measured separately: it also rewrites remote objects).

## Arms

| arm | rule |
|---|---|
| never | no remote rewrite; fully dead objects are still collected (F33's behaviour) |
| pin | incumbent: repack and remote compaction at MaxLivePercent 50 |
| thr25/50/75/90 | object-level: rewrite every live member of an object whose live bytes are below t of its size |
| cb:S | economic, object-level, parameters derived from scenario S's prices (below) |

cb rewrites an object when `dead * min(H, max(age, 1)) > 2*K*live + R0 + size*max(0, MinDur - age)`,
all in byte-weeks of storage: K = (egress + retrieval per GB) / (storage per GB-week)
(a cleaning reads its live bytes and reads the new object back), R0 = 3 GET-class
plus 2 PUT-class requests / storage per byte-week, MinDur = the class's minimum
storage duration, H = 52 weeks (horizon cap; age as the remaining-life estimate).
No threshold or percentage is chosen by hand; only H is a stated assumption.

## Price scenarios (US list prices, read 2026-12-15)

| scenario | storage $/GB-mo | egress $/GB | retrieval $/GB | GET /1k | PUT,LIST /1k | min duration | min object |
|---|---|---|---|---|---|---|---|
| S3std-region | 0.023 | 0 | 0 | 0.0004 | 0.005 | 0 | 0 |
| S3std-internet | 0.023 | 0.09 | 0 | 0.0004 | 0.005 | 0 | 0 |
| S3IA-region | 0.0125 | 0 | 0.01 | 0.001 | 0.01 | 30 d | 128 KB |
| S3GIR-region | 0.004 | 0 | 0.03 | 0.01 | 0.02 | 90 d | 128 KB |
| S3GIR-internet | 0.004 | 0.09 | 0.03 | 0.01 | 0.02 | 90 d | 128 KB |
| R2std | 0.0185 | 0 | 0 | 0.00036 | 0.0045 | 0 | 0 |
| R2IA | 0.01 | 0 | 0.01 | 0.0009 | 0.009 | 30 d | 0 |
| B2 | 0.00695 | 0 (within 3x stored) | 0 | 0 | 0 | 0 | 0 |

Sources: R2 and B2 from their own pricing pages; S3 minimum durations, minimum
object size and free DELETE from the AWS S3 pricing page; S3 unit prices from a
dated secondary summary (the AWS page renders its tables client side). Prices
are inputs, not results: every claim is per scenario, and K, R0 and MinDur are
the only way prices enter a decision.

## Metric

Total cost of a run under a scenario (`code/cost.py`): storage of every remote
object for its observed life (at least MinDur if deleted, at least the minimum
object size), plus requests, plus GET bytes times (egress + retrieval), plus a
26-week tail of the final remote bytes (the store outlives the run). Summed over
seeds per (workload, scenario). "Ratio" = cost / cheapest arm's cost in that cell.

## Splits

- Dev: edit, append, churn, immutable, small (seeds 1, 2) and real-dev (zeros3 non-test
  sources at 40 commits, keep-last 4).
- Held-out: fanout (seeds 101, 102), edit, small, immutable (seed 101) and real-held
  (zeros3 `*_test.go` at the same 40 commits). 26 steps synthetic, 40 steps real.
- A/A: never and pin on edit seed 1, run twice; costs must agree within 1% in
  every scenario, else every margin below 1% of the A/A spread is void.

## Hypotheses (pass rules)

- H1 (F33 reproduced): under never, edit/churn/fanout end with remote live fraction below
  0.6, and every remote DELETE in never removes a wholly dead object.
- H2 (incumbent): pin is within 1.10x of the best arm in the zero-transfer-fee scenarios
  (S3std-region, R2std, B2) for at least 4 of 6 dev workloads, and at least 1.30x the best
  in S3GIR-region for at least 4 of 6 dev workloads.
- H3 (economic cleaner, held-out): the matched cb arm is within 1.10x of the best arm in at
  least 90% of held-out (workload, scenario) cells, and its mean ratio over held-out cells is
  below that of never, pin and every thr arm.
- H4 (no universal threshold, held-out): no single fixed arm (never, pin, thr*) is within 1.10x
  of the best in every scenario of any held-out workload.
- H5 (read-back): in never, GET bytes are at least 0.95x PUT bytes (offload verification
  reads every uploaded byte back), so under retrieval or egress fees verification costs at
  least as much transfer as the data written.
- H6 (bundling under online placement): in the small workload, at most 5% of remote objects at
  the end of any arm hold more than one pack.

Exploratory (no pass rule): carry overfetch, temporary duplicate bytes, cold-read GETs and
latency after each policy, proof-refresh economics, LIST/clock-skew behaviour, fault tests.
