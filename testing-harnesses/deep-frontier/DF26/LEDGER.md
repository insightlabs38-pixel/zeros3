# DF26 ledger

Run token `7d591b85d06778b29d0446c8840084d1`. Claim `c0abd58` on base `315bf4e`. `315bf4e` is this
invocation's first claim: it went out with an empty `Run:` line (token generator missing) and was superseded
at once by `c0abd58`. Neither commit has a tree change. Base engine `fc57cd2` (DF25 close).

## Reconciliation checkpoint (before implementation)

- **Baseline:** research/next `fc57cd2`. Predecessors are closed: DF23 by its report and qualification receipt
  (legacy), DF24 by `0b01148`, DF25 by `fc57cd2`. Main is `2ac9cab`, unchanged. Host: 4 vCPU, 15 GiB, ext4,
  Go 1.27.0.
- **Verified current behaviour, not taken from reports.** The ack contract is a journal group fsync, then the
  watermark (FB-01R). Callers apply namespace changes only after a successful append. Any write or sync failure
  poisons the journal until reopen. Payload `ENOSPC` maps to 500. There is no foreground admission (DF20's
  finding still holds). The optimizer has a reserve (`ReserveFreeBytes`), but maintenance, recall, the remote
  page cache (DF23, 1 GiB) and the plan cache (DF24, 256 MiB) do not. Per-request ingest buffers are bounded
  (pipeline), but the number of requests is not.
- **Probe (24 MiB tmpfs, before any change):** PUT fill, then another tenant, then DELETE ×8, then maintenance,
  then PUT. The third DELETE hit journal `ENOSPC` and poisoned the store. Prune and maintenance then reclaimed 0,
  and every later write failed until restart.
- **Ranked gaps:** (1) journal poisoning on a transient condition, which is an availability loss, not data loss;
  (2) nothing keeps headroom for the operations that free space; (3) maintenance near full fails as a whole
  (found by the churn test); (4) disposable caches compete with authoritative data for blocks; (5) upload
  memory grows with connections; (6) 500 makes SDKs resend bodies.
- **Plan:** fix in place at the existing boundaries (journal rollback, `ingestRequestBody`, `maintSelectPacks`,
  `remoteDiskCache.put`, `rgPlanCache.room`, `remoteRecall`). No new journal and no format change. Measure on a
  real tmpfs with an oracle, plus a control for each change.
- **Deferred:** recovery cost at scale (part D), locator and structural fault cuts, and a GET memory budget (DF27).

## Milestones (all pushed under this token)

| Commit | Content |
|---|---|
| `611679a` | free-space floor admission (507), transient journal ENOSPC, unit/HTTP tests, FB-01 test updated |
| `ee19924` | tmpfs disk-full recovery test (no restart) |
| `446aeed` | remote page cache / plan cache yield, recall refusal, remote low-disk test |
| `354f155` | maintenance space-fit (whole floor) + churn test |
| `318d265` | maintenance may use ¾ of the floor (churn A/B), docs, source map |
| `92e090a` | bounded concurrent uploads (503 SlowDown), slot tests, receipts |
| `a477f50` | **tested engine**: gofmt, OPERATIONS.md |
