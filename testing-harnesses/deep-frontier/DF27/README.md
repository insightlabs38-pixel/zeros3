# DF27: autonomous storage optimization

**Verdict: DF27_SCHEDULER_EFFECTIVE.** `serve -maintenance optimize` runs representation optimization
online, with no server downtime. It does this through a native bounded scheduler (`zeros3.go` §13d4) that is
safe under signed churn and restart. It met the frozen rules for storage, starvation and correctness on dev
and held-out. It failed the frozen CPU rule on both sets and the final-store rule on held-out. The economic
case for the bounded policy over eager is therefore not shown. Method: [METHOD.md](METHOD.md); rerun:
[REPRODUCE.md](REPRODUCE.md); audit and decisions: [LEDGER.md](LEDGER.md); receipts: [raw/](raw/).

**What runs automatically.** Commits mark their family dirty (bucket + key prefix up to the last `/`). The
families are coalesced, with at most 1024 tracked before they collapse to a whole-store pass. A family is due
once it has been quiet for the settle time (`-optimize-settle`, 10m) or once its oldest change reaches
`-optimize-max-delay` (1h), whichever comes first. The single maintenance runner then runs a scoped
`AuthorityOptimize` slice. The slice is bounded by `-optimize-work-mib` (256), separated by the duty gap,
skipped near the free-space floor, and yields to foreground traffic with `-background-yield`. If records
changed, a reclaiming maintenance pass follows. A restart reconstructs pending work as one whole-store pass.
Failures back off from 1 min, doubling up to 1 h. `GET /_zeros3/v1/maintenance` reports pending families,
oldest age, slices and the last slice. Nothing new deletes or offloads data on its own. The optimizer only
publishes records and retires CDC pins, and grace-period reclamation stays with the existing pass.
`authority optimize -apply` (offline) is unchanged.

| frozen rule (bounded: settle 2, max delay 3 epochs) | dev | held-out |
|---|---|---|
| 1 mean store ≤ 0.85× deferred | 0.572 PASS | 0.522 PASS |
| 2 background+drain CPU ≤ 0.60× eager | 0.971 FAIL | 0.968 FAIL |
| 3 oldest pending ≤ max delay + 1 | 3 PASS | 3 PASS |
| 4 final store ≤ 1.05× min(eager, deferred) | 1.000 PASS | 1.150 FAIL |
| 5 deep verify, exact reads, 0 scheduler failures | PASS | PASS |
| 6 whole-read p99 during ≤ 2.0× before (adaptive yield) | 1.91 PASS | — |

**Storage.** Quiet-only settling (DF20's rule) starves families that keep changing. Dev mean store was
18.77 MB, against 12.78 MB for bounded and 22.36 MB for deferred, with work waiting 9 epochs. Eager is
smallest (12.36 MB dev, 3.26 MB held-out) but writes more (write amplification 1.60 vs bounded 1.55).

**CPU (negative).** After DF24's plan cache, an eager slice reuses almost all of its analysis. Batching
changes therefore saves about 3% of CPU, not the 40% the rule required.

**Final store (negative).** Plans are path-dependent. On held-out, bounded ended at 4.98 MB, against 4.33 MB
for eager and 4.45 MB for deferred.

**Foreground cost.** Whole-read p99 (before → during optimization):

| configuration | before (ms) | during (ms) |
|---|---|---|
| no yield | 73.1 | 133.7 |
| adaptive yield | 70.6 | 135.0 |
| 32 MiB slices + 50% duty | 73.0 | 97.3 (71.1 in the gaps) |

The adaptive yield did not measurably help. Smaller slices with a duty gap are the effective lever.

**Real binary.** `smoke.py` (raw/smoke.json) ran `serve -maintenance optimize` over HTTP with SigV4, uploading
16 DF20 objects. It took 8 slices, 1 convergence and 0 failures, and all reads were exact. The restart
published nothing. The DF27 base binary (`c8723af`) passed `verify -deep` on the result, so there is no format
change. Max delay bounds when work becomes due, not when a backlog larger than one slice finishes: there, the
wait reached 37.7 s against a 10 s max delay.

**Fixes found along the way.** A kept delta now keeps its recorded depth in planning (pre-existing
"no base record is shallow enough" stuck failures). Audit fixes F8-001 (CRITICAL, remote collection fails
closed), F7-002 (feature fence reads across pieces) and F8-003 (remote staging swept), plus F8-002
documentation.

**Qualification** (frozen engine `fcc250c`, raw/qualification.txt): QUALPLACEHOLDER

**Limits and handoffs.** All runs use virtual-clock lifecycle lanes and one 4-vCPU host; there are no
production traces. Small slices repeat O(N) shortlist work, because shortlists are not cached while a pass
defers (1 MiB slices did not drain). Open handoffs:
- Adaptive slice and duty sizing from measured foreground latency.
- The plan-cache footprint (fixed 256 MiB).
- A GET memory budget.
- Audit items F8-004..007, F7-001 hygiene and F7-003.
