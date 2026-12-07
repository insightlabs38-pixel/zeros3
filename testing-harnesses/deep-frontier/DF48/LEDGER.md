# DF48 LEDGER

## Claim
- Run token: fb2b995f82052916b206acc22d09c515 (32 hex, checked before the claim commit)
- Claimed: 2026-12-07T02:35:09Z, lease until 03:20:09Z (claim 6977598, verified on the remote)
- Source: research/next 7c4bd244 (DF47 close, DF47_PARTIAL), engine 470f6612
- Frozen main 2ac9caba60cc050a595cefef7b791aa718803c0e untouched. Audit branches read only: audit/df-f7-f14 at
  b965e7f6 (F21 close, no later Duet commit at claim or at the freeze), audit/dot f92653c2.
- Heartbeats/checkpoints: 603f34e (phase A), f62932f, 603d429 (memo checkpoint), 1b6a71c (freeze h48).

## Reconciliation
- DF47 closed PARTIAL (plain carry + live-cover repair; cold dictionaries through churn open). Root-qualify 2280 =
  2032 + 248 skip; authority hook 1923 + 237, native 109 + 11, G1 PASS; FB03 hook-only flake acknowledged.
- DF43 handoff: D43-I5 (quiet gate), I6 (incremental mark), I8 (streaming protected set). DF43 wrote that I5 was
  not implemented; in fact a dirty gate exists since FB-03 (`maintIdle`, section 13d3): scheduled ticks are
  skipped after a pass that found nothing until the journal sequence, the event count or the sealed pack set
  changes, at most 24 h. It never applies to explicit passes or to passes after any work.
- DF45-47 touched plan cache, cold codec and repack; none changed the mark. DF42 caches are purged wholesale by
  history prune (`applyHistoryPrune` -> `purgeReadCaches`), which the runner calls before every pass that prunes.

## Phase A (raw/phaseA, DF47 engine unless noted)
- maint-1k/8k/200k.tsv: online pass cost at 10k/60k/200k objects; 0.1/1/10% changed and no-op passes cost the same
  (DF43 reproduced): 200k small objects ~1.3-1.4 s CPU, ~430 MiB allocated per pass.
- CPU profile (200k no-op): analyzeManifest 46% (record read 20%, decode 20%, SHA-256 5%); merge bookkeeping 16%
  (uuid string maps, per-root subject strings); locator lookups twice per manifest; pack usage 6.5%; GC.
  Each packed manifest was hashed three times (record verify, analyzeManifest, chunk-list id).
- Gate audit (zeros3.go): inputs outside journal/events/pack set: TIER_POLICY.json (edited by another process ->
  placement changes, but the gate skipped up to 24 h); a staging file younger than the 10-minute sweep margin
  (the pass found nothing, the gate then skipped until the 24 h recheck). Remote, quarantine, retire grace,
  rotation, multipart expiry and DF41 release were already covered (pass reports or the tick check).

## Decision ledger
- D48-D1 (lean exact analysis): binary manifests decoded straight to digest rows (same validation function,
  `decodeBinaryManifestRows`); bytes proven by the record read are not re-hashed. Screening ab1: no measurable
  CPU change alone (fresh arm within noise of base); kept because it is exact and cuts per-manifest allocation.
- D48-D2 (mark memo, adopted for h48): verified closures kept from one online mark to the next, reused by
  scheduled passes only, with a rotating fresh slice (1/8 per mark), drop on any issue, forget on prune, 64 MiB
  budget. Screening ab1 (200k): no-op CPU 1.34 -> 0.82-0.99 s, alloc 431 -> 207 MiB. After skipping locator
  lookups of memo hits and pre-sizing the uuid maps, the residual is namespace enumeration, merge, pack usage.
- D48-D3 (gate inputs, adopted): tier policy stamp (inode, size, mtime) in the idle key; staging due time.
- D48-D4 (not pursued): a persistent or refcounted live set (true O(changes) mark). Authority and representation
  closures depend on mutable records, not only on the manifest digest; maintSelectPacks and dead-file listing are
  O(store) independently. Recorded as D48-I1/I2 with the measured residual.
- D48-D5 (not pursued): precise purge instead of wholesale purge on prune (D48-I3).
