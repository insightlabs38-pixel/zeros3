# DF27: autonomous storage optimization

**Verdict: DF27_SCHEDULER_EFFECTIVE.** `serve -maintenance optimize` runs representation optimization
online, with no downtime, through a native bounded scheduler (`zeros3.go` §13d4). The scheduler is safe under
signed churn and restart. It met the storage, starvation, correctness and foreground rules on dev and
held-out. It failed the CPU rule on both and the final-store rule on held-out, so the economic case over
eager is not shown. See [METHOD.md](METHOD.md) (frozen rules), [REPRODUCE.md](REPRODUCE.md),
[LEDGER.md](LEDGER.md) (audit, decisions) and [raw/](raw/) (receipts).

**Automatic.** Commits mark their family dirty (bucket + key prefix up to the last `/`). Families are
coalesced; past 1024 they collapse to a whole-store pass. A family is due once it has been quiet for
`-optimize-settle` (10m) or its oldest change reaches `-optimize-max-delay` (1h). The maintenance runner then
runs one scoped `AuthorityOptimize` slice: bounded by `-optimize-work-mib` (256), spaced by the duty gap,
skipped near the free-space floor, yielding with `-background-yield`. If records changed, a reclaiming pass
follows. A restart re-queues one whole-store pass; failures back off from 1 min to 1 h.
`GET /_zeros3/v1/maintenance` reports pending families, oldest age and slices. Nothing new deletes or
offloads on its own: the optimizer publishes records and retires CDC pins, and reclamation stays with the
grace-period pass. **Operator-triggered:** `authority optimize -apply` (offline) is unchanged.

| frozen rule (bounded: settle 2, max delay 3 epochs) | dev | held-out |
|---|---|---|
| 1 mean store ≤ 0.85× deferred | 0.572 PASS | 0.522 PASS |
| 2 background+drain CPU ≤ 0.60× eager | 0.971 FAIL | 0.968 FAIL |
| 3 oldest pending ≤ max delay + 1 | 3 PASS | 3 PASS |
| 4 final store ≤ 1.05× min(eager, deferred) | 1.000 PASS | 1.150 FAIL |
| 5 deep verify, exact reads, 0 scheduler failures | PASS | PASS |
| 6 whole-read p99 during ≤ 2.0× before (adaptive yield) | 1.91 PASS | — |

**Findings.**
- **Storage:** quiet-only settling (DF20's rule) starves active families, with work waiting 9 epochs. Dev mean
  store: quiet-only 18.77 MB, bounded 12.78, deferred 22.36, eager 12.36 (eager write amplification 1.60 vs
  bounded 1.55).
- **CPU (negative):** with DF24's plan cache, eager slices reuse nearly all their analysis, so batching saves
  only about 3%.
- **Final store (negative):** plans are path-dependent; held-out bounded ended at 4.98 MB vs 4.33 for eager.
- **Foreground:** whole-read p99 before → during optimization was 73.1 → 133.7 ms without yield and 70.6 →
  135.0 with adaptive yield, so the yield did not help. 32 MiB slices with 50% duty gave 97.3 during and 71.1
  in the gaps; smaller, gapped slices are the lever.

**Real binary.** `smoke.py` (raw/smoke.json) ran `serve -maintenance optimize` with SigV4 PUT/GET of 16 DF20
objects: 8 slices, 0 failures, exact reads, and the restart published nothing. The DF26-engine base binary
(`c8723af`) passed `verify -deep` on the result, so there is no format change. Max delay bounds when work
becomes due, not when a backlog larger than one slice finishes: there the wait reached 37.7 s against 10 s.

**Fixes.**
- Planning now uses a kept delta's recorded depth (pre-existing "no base record is shallow enough" stalls).
- Audit fixes F8-001 (CRITICAL, remote collect fails closed), F7-002 and F8-003, plus F8-002 docs.

**Qualification** (frozen `fcc250c`, raw/qualification.txt):
- Root suite in 10 partitions: 1871 pass, 0 fail, 233 env-gated skips.
- Targeted `-race` (41 tests): 0 races, after a test-only drain fix (`224a317`) for a fixed deadline the run
  had exceeded while still progressing.
- Fuzz: 6 decoders × 30 s.
- `go vet`, source map and the stdlib-only standalone build are clean.

**Limits and handoffs.**
- Virtual-clock lanes on one 4-vCPU host; no production traces.
- Small slices repeat O(N) shortlist work (1 MiB slices did not drain).
- Open: adaptive slice and duty sizing, the plan-cache footprint, a GET memory budget, and audit items
  F8-004..007, F7-001 and F7-003.
