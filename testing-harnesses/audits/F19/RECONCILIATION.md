# F19 reconciliation

## Baselines
- Primary: `195bb29` (DF32 close, DF32_EFFECTIVE). Tested engine `923d85a`; `zeros3.go` and `go.mod` are
  byte-identical between the two. Binary built with the repo-pinned toolchain (go 1.27.0).
- Reference: F18 at `48f26a3` (DF31 close). F18's dev manifest is reused byte for byte (2502 objects, 154.8 MB), so
  F18 receipts and F19 receipts describe the same bytes; F19 adds a chronological trace on top (code/make_trace.py).
- Main `2ac9caba` unchanged at claim; audit/dot read only.

## What changed since F18 that matters here
- DF32 adopted F18-001 (adaptive soft limit) and parallel planning (min(GOMAXPROCS,8) workers) and parallel apply
  preparation. DF32's profile of the remaining plan: generate 93% (trial encodes `memOpts`/`pairOpts` 76% of it,
  warm verify 16%, representation options 7%, region candidates 1%, features ~0). So discovery is no longer a cost;
  the cost is encoding candidate pairs and verifying shortlists. A write-time design that only "remembers
  discovery" saves ~1% of optimize; it must avoid trial encodes or the pass itself to matter.
- F18-010 (offer the key's forced root as a candidate) is INTEGRATE_CANDIDATE, not yet in the engine.

## The ingest-to-maintenance pipeline (real symbols, DF32)
PUT: `ingestStream` (CDC v1 16/64/256 KiB, SHA-256 identity; direct packs for large bodies with optional ingest
DEFLATE `ZEROS3_DIRECT_PACK_COMPRESS=auto`, small-object segments with group commit, loose CAS) -> `commitIngested`
builds an immutable `manifestV1` and calls `publish(publicationIntent)`: the visibility-journal record is the
acknowledgement point; `objSetCK` sets the namespace overlay and, under `serve -maintenance optimize`, calls the DF27
scheduler's `note(ck, size)` (family = bucket + key prefix up to the last '/', `optScopeOf`). An overwrite or delete
archives the previous root (`archiveVersionLocked`, section 7c) - history is retained until `PlanHistoryPrune` /
`ApplyHistoryPrune` (keep-last / older-than).
Write-time precedent already in the engine: `maybeBuildRep` / `repAfterCommit` build format-aware representations
inline (before the namespace step) or deferred (bounded memory-only worker pool after the CDC commit; abandoned work
is gc-able, CDC is always a correct read). No delta is formed at write time.
Maintenance: `AuthorityOptimize` -> `rgBuild` (walks every live manifest via `eachLiveManifest` and loads every body
record, even for a scoped pass; out-of-scope contents are neither targets nor bases) -> `generate` (features,
region discovery or the research `discover` hook, `pairOpts` trial encodes per candidate x locality {0,32,256},
warm verify, `repOpts`) -> partition search (Edmonds start, moves, oracle) -> apply (prove, publish body records:
`bodies/<sha>.body`, CDC pin / REP / DELTA, depth <= 2, bases <= 2 under the serve policy). Under order `newest` the
newest version of every multi-version key is forced CDC (`allowed`: a newest node may keep its current form). Reads:
`headServed` -> served manifest -> body record (delta programs replay through their bases). Reclamation: `gc`
(liveness from manifests and body records), `repack -recompress` (DEFLATE hot/warm, LZRC cold), `compact`.

State of one object over its life (deferred design): CDC chunks packed at arrival -> history entry on overwrite
-> body record after an optimize pass -> its unique CDC chunks become garbage -> gc + repack reclaim them.

## Unknowns at claim (what F19 measures)
1. How much of the eventual optimized benefit a write-time action captures, and when (time series, not finals).
2. What the write-time action costs per arrival (CPU, latency, wasted work on identical and unrelated overwrites).
3. Whether write-time work removes later work or only moves it (the drain after a write-time lane).
4. Whether publication and failure semantics survive (exactness of every current and retained version; rollback).
5. Whether the online information available at arrival (predecessor, content, family) is enough.

## Rejected as redundant
- Discovery caching at write time (DF32 profile: region candidates 1%, features ~0).
- Re-measuring the soft limit, parallel planning, ADDROOT, cand1 / nextN orientation (F18 / DF32 settled them).
- A new general plan cache (DF24 already caches analysis by content and executable).

## Chosen questions and lanes (all on DF32 at `195bb29`, same trace, same drains)
- `cdc`: no write-time action (deferred reference: S0 = CDC-only drain, Sopt = optimize drain).
- `epoch`: DF27 analog - one default serve-policy optimize pass per epoch over the families written in it.
- `ard`: arrival-time reverse delta - when a PUT replaces a key's content, the archived predecessor is encoded
  against the arriving content in one key-scoped pass with one candidate (newest stays CDC).
- `fwd`: arrival-time forward delta - the arriving content encoded against its predecessor (order oldest).
- compression at arrival (`ZEROS3_DIRECT_PACK_COMPRESS=auto`) as the strong simple online control.
- Offline bound: the optimize drain of each lane (eventual), and Sopt.
Metric: retained = (S0 - Snew) / (S0 - Sopt) with S measured after the same CDC-only drain.
