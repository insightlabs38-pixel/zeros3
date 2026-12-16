# LR1056: expiry hints change rewrite value only if genuinely guaranteed
- [InftyDedup, FAST 2023](https://www.usenix.org/conference/fast23/presentation/kotlarska),
  §3 and §5, uses reliable file-expiration dates to bound cloud container
  value. [GlobalStore, PVLDB](https://nacrooks.github.io/bibliography/publications/2025-vldb-skystore.pdf),
  §3, separates break-even rules from a future-knowledge oracle for a
  different placement problem. [ACOS, FAST 2026](https://www.usenix.org/system/files/fast26-baron-updated.pdf),
  §3.3, ranks containers by space reclaimable after grace; physical
  compaction and parity recomputation are not object-tier billable costs.
- Python model: normalized byte-weeks, weekly evaluation, monotone live
  schedules, one optional rewrite, and a same-action oracle. Groups at
  different hint coverages share the same traces. No hint for right-censored
  tails. The cost includes reads, requests, and early-deletion charges of
  both the old object and any replacement.
- 81 groups × 256 replayed traces. At read cost 4 and minimum 13 weeks,
  deliberately short-lived cohorts cost ~62,290 with age-proxy first-rewrite
  vs ~43,710 with reliable complete expiry (117 vs 15 rewrites). Keep-only
  costs 43,968; one-rewrite oracle 43,702. Mixed cohorts at the same point
  improve ~99,203 to ~94,189. Censored cohort unchanged. These are model
  units, not estimated deployment bills.
- Hold production. A mutable root, snapshot hold, reader grace, reused
  component, or restoration can invalidate claimed expiry. A next test
  needs a real closed cohort and measured physical retention, never the
  oldest name's TTL as a bound on bundle life.
- Reproduce: python3 lr1056/model.py; sha256sum -c lr1056/SHA256SUMS.
