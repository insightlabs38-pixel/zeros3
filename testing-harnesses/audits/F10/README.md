# F10 · Performance economics and resource scalability

**Verdict: LIMITED.** The plan cache pays for itself where unchanged passes revisit retained history, but its eviction rules waste the space and CPU budget in three ordinary situations: after an executable upgrade, after retention, and near a full disk. No data loss or incorrect bytes were found. Audited source `a477f50` (DF26 tested engine); the same code is in provisional `540ea4b`. [Ledger](LEDGER.md) · [Findings](FINDINGS.tsv) · [Method](METHOD.md) · [Reproduce](REPRODUCE.md) · [Patches](patches/README.md)

## Findings

| ID | Sev | What |
|---|---|---|
| F10-001 | MEDIUM | Plan cache never evicts entries no pass can use while it is under budget, and then refuses every new entry. After an upgrade with an 8 MiB budget the DF20 lifecycle gets 0 hits for the rest of the run, at cache-off CPU, holding 8.4 MB. Candidate patch + test. |
| F10-002 | MEDIUM | At the DF26 free-space floor the plan cache stops growing but gives nothing back: a signed PUT gets 507 while 13.9 MB of mostly stale cache sits on the filesystem. Mitigation patch + test; full fix needs the space gate to trim disposable caches. |
| F10-003 | LOW | Remote disk cache allocates 1.25× its accounted bytes for scattered pages (slots not block aligned); 1.24× its bound at peak. |
| F10-004 | LOW | The 256 MiB plan-cache budget counts logical bytes; small entries allocate 1.83×. |
| F10-005 | LOW | DF17's write-pricing gap is still open: optimize-phase writes 2.5× planned transition writes, 5.3–6.3× with placement; tiny transitions up to 48×. |
| F10-006 | LOW | After retention 95–97% of the plan cache is unused and kept (9–13× the authoritative store). |
| F10-007 | LOW | Unchanged and small incremental passes are store-proportional in CPU (about n^1.15): 91% of an unchanged pass at 3,072 contents rebuilds and queries the resemblance index before settled partitions are skipped. |

## Economics in one table (DF20 typescript-js + mime-json, 73 MB ingested)

| | cache on | cache off |
|---|---:|---:|
| Optimize CPU, retain-all lifecycle | 58.1 s | 264.4 s |
| Unchanged quiet pass | 0.5 s | 24.4 s |
| Net device writes ÷ logical | 1.53 | 1.13 |
| Final allocation (authoritative + cache) | 2.0 + 26.7 MB | 2.0 MB |
| Optimize CPU, churn with per-epoch retention | 31.5 s | 51.2 s |

The retain-all lane saves 7 CPU-seconds per MB of extra writes; with per-epoch retention it is about 1 CPU-second per MB, and the cache holds 9× the store. See [Ledger](LEDGER.md) for budgets 8/24 MiB, patched lanes, memory and disk pressure.

## Scaling

DF24's generated ladder (192 KiB contents, 3 versions per family) on this host: an unchanged pass costs 0.16 / 0.77 / 3.99 CPU-s at 193 / 769 / 3,073 contents (0.85 → 1.30 ms per content, about n^1.15), and a 3-change incremental pass costs the same as an unchanged one at 3,073 contents (4.04 s, 21 encodes). Encodes and work bytes are change-proportional as DF24 claims; CPU is store-proportional, and the profile puts 4.0 of 4.4 CPU-s in candidate generation (F10-007). At the default 256 MiB budget with 1,024 families (64.5 MB of entries per executable), the 4th simulated upgrade fills the cache with earlier executables' entries: from then on every unchanged pass costs 110–119 CPU-s instead of 3.7; with the F10-001 patch every upgrade is warm again by its 3rd pass (F10-001; [Ledger](LEDGER.md#scaling-generated-families-df24s-ladder-shape-not-authentic-data)).

## What was not covered

- GNU-hosted DF20 families (ftp.gnu.org refused by the egress proxy; no mirror used); two authentic families, not DF24's seven.
- Real cloud, remote GET cost, slow links and signed-HTTP service latency (p99) under maintenance; DF27's scheduler (not closed).
- Cold-read pricing (DF17's 1.8×): would need dropping the shared host's page cache. The `authority` CLI memory path (192 MiB default soft limit) was read in source only.
- Full root suite NOT RUN; patches are proofs of concept verified by focused tests and a focused race run.

## Recommended order (DF27–DF31)

1. Adopt F10-001's eviction rule (or an equivalent) and drop unused entries on retention (F10-006): one change fixes the upgrade lock-up and the dead footprint.
2. Make the space gate or online maintenance trim plan-cache and remote-cache before refusing a payload (F10-002).
3. Count allocated blocks in both cache budgets (F10-003, F10-004).
4. Price a fixed per-transition write cost and staging in `rgDefaultModel` (F10-005).
5. Set a heap limit from the cgroup (or document GOMEMLIMIT) for in-process optimization.
6. Derive candidates only for partitions that are not settled (F10-007) before scaling stores past about 10K contents.
