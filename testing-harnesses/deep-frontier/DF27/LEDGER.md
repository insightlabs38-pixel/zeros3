# DF27 ledger

Run token `294e4ebd985576e224dad9d8dfa9db97` (claim `0fc0b7a`; `c8723af` was an empty-token claim it supersedes).

## Reconciliation checkpoint (2026-12-03T05:15Z)

- **Baseline:** `6e24966` (DF26 close; engine = DF26 tested `a477f50`), Go 1.27.0, 4 vCPU, 15 GiB RAM,
  ext4-like overlay. `zeros3.go` 132,584 lines. Corpora: DF20 histories re-fetched, every SHA-256 matched.
- **Predecessors:** DF23 legacy close (report + qualification receipt, `506c825`), DF24/25/26 structured closes,
  all EFFECTIVE. Audit `audit/df-f7-f14`: F7, F8 claimed at 04:55Z, no findings published.
- **Already done, reused:** DF24 plan cache + `OptimizePolicy.WorkBudget` (bounded, convergent slices,
  `deferred`); online maintenance B4 epochs/pins/grace (13d2), dirty gate (13d3), duty cycle, rewrite/stage
  budgets; DF26 free-space floor and `space_deferred`; DF23 page cache + bandwidth-aware read-ahead.
- **Gap, ranked:** (1) `authority optimize -apply` takes the exclusive store lock, so representation
  optimization needs server downtime; nothing schedules it. (2) Quiet-only settling starves continuously active
  families (DF20 failed rule); the bounded-delay fix exists only in a test harness (DF21). (3) Each optimize pass
  rebuilds the graph from every live manifest and record (O(N) residual, DF24 0.19 s at 193 contents), so an
  ungated periodic pass is a whole-store scan. (4) Plan cache footprint (38 MB beside a 6.3 MB store) has a fixed
  256 MiB budget. (5) GET memory unbounded (DF26 handoff). (6) Archive placement uses `gcOffline` (offline only);
  the online equivalent is maintenance with raw recompression.
- **Safety argument to verify:** the optimizer never deletes chunks; it publishes records by atomic rename and
  retires only CDC pins whose chunks are present. Online maintenance's mark reads records and the
  namespace; if the optimizer and maintenance passes are serialized in the one runner goroutine, a record
  published between passes is in the next mark, and readers holding an older record are drained by G1/G2.
- **Hypotheses / falsifiers:** H1 a native scheduler running optimize slices in the maintenance runner is safe under
  concurrent signed PUT/GET/DELETE (falsifier: any inexact read, deep-verify issue or lost key under churn).
  H2 bounded-delay settling (quiet Q, max age D) beats eager on CPU and quiet-only/deferred on time-integrated
  storage (falsifier: byte-epochs not below deferred's, or CPU not below eager's, on dev and held-out).
  H3 foreground p99 under scheduled work stays within a stated factor of no-maintenance (falsifier: measured).
- **Sequence:** scheduler core with virtual clock → serve wiring + status → concurrency/restart tests → native
  lifecycle lanes (dev tune, held-out confirm) → foreground interference → caches/plan-cache budget if headroom.
- **Deferred:** remote/tier auto-placement beyond existing policy (no unconfigured offload); real cloud.

## Audit dispositions (audit/df-f7-f14 at `f585174`, F7 and F8 closed COMPLETE)

| id | sev | disposition at DF27 |
|---|---|---|
| F8-001 | CRITICAL | **Fixed** (`5b650e5`): audit patch applied; `TestF8RemoteCollectFailsClosed` fails 3/3 at our head without it, passes with it; DF22/DF23/DF26 remote regressions pass. |
| F7-002 | MEDIUM | **Fixed** (`5b650e5`): feature fence reads the header across pieces and fails closed; reproducer imported (`zeros3_f7_feature_test.go`), fails without the patch. A transient read now fails the slice (scheduler backs off). |
| F8-003 | LOW | **Fixed** (`0132b50`): `recall-`/`stub-` staging swept by the online age rule; `TestDF27SweepRemoteStaging`. |
| F8-002 | HIGH | **Docs fixed** (`0132b50`, OPERATIONS.md); per-copy identity in REMOTE.json deferred to the remote batch. |
| F7-001 | LOW | Disproven by the auditor; test-hygiene change deferred (not DF27's path). |
| F7-003 | LOW | Deferred to DF29 (scrub/trace of routed-around media faults). |
| F8-004/005/006/007 | MEDIUM/LOW | Deferred: remote compaction, re-offload, sidecar reporting, re-init refusal (remote lifecycle batch). The DF27 scheduler adds no remote action. |

## Scheduler finding

The churn test exposed a pre-existing optimizer defect (reproduced with no concurrency, 2 of 6 seeds): a kept
delta keeps its recorded depth after its base became shallower; the planner modeled the shallower chain, so a
dependent at max depth failed publication ("no base record is shallow enough") on every pass. Fixed in
`rgEval.depthWalk` (`79a7eaa`), `TestDF27KeptRecordDepth`.

## Measurement and freeze (2026-12-03T06:20Z)

- Lifecycle lanes 2 sets × 5 policies and four foreground lanes ran one at a time on the candidate
  (`raw/lifecycle.jsonl`, `raw/foreground.jsonl`); `summarize.py` evaluates the frozen rules (1, 3, 5, 6 pass;
  2 fails both sets; 4 fails held-out). Nothing was retuned after the lanes ran.
- `summarize.py` service rule: oldest pending is the max of per-epoch `pending_epochs` and the lane's
  `max_waited_epochs` (the per-epoch column alone misses a family that waits across the final drain).
- Smoke on binaries rebuilt from the frozen `zeros3.go` (`fcc250c`) and base `c8723af`
  (`raw/smoke.json`): earlier 403s were the smoke script's credentials, not the server.
- Final qualification started at 06:21Z on `fcc250c`; audit updates arriving after this are not
  integrated unless they compromise the evidence.

## Close (2026-12-03T06:55Z)

Qualification on frozen `fcc250c` (`raw/qualification.txt`): root suite 1871/0/233, targeted race clean after
the test-only drain fix `224a317`, fuzz, vet, source map, standalone build, old-binary deep verify. No audit
update was integrated after qualification began. Verdict DF27_SCHEDULER_EFFECTIVE: rules 1, 3, 5, 6 pass;
rule 2 (CPU vs eager) fails on both sets and rule 4 (final store) on held-out; handoffs in README.
