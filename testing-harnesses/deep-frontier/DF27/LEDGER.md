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
