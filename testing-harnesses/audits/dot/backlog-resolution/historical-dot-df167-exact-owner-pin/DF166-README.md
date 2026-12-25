# DF166: remote bytes are cleaned only when they can be freed

Pin research/next 0ab0dc7f (engine 24ce0cc2). Candidate engine f6b56233. Contributor slot 3; integrator DF167. MB = 10^6 bytes.
Everything ran against an in-process loopback endpoint; dollars are modeled (`code/sum.py` states the prices and where they come from).

## Cost map: what the pin paid for nothing
- **Cleaning without reclaiming.** Rewriting a mostly dead remote object uploads its live bytes again; the gain is the old object's
  deletion. The pin did it without asking whether that delete could happen: on unmanaged stores and during a collection hold (collection
  refuses), and for objects a backup names (kept until its release, and roots never expire).
- **Members rewritten alone.** Without prices, a half-dead member of a mostly live bundle was rewritten, which frees nothing remotely.
- **Collection traffic.** Each one, up to one per 15 minutes under churn, listed the prefix, listed `meta/roots/` again and downloaded every root manifest.
- **One refused delete stopped everything.** An object under a retention policy or hold ended each collection at the same place.

## What changed (zeros3.go: 13d2 selection, 13g remote, 13g2 managed)
1. **`remoteCleanSelect` decides per object, for the fixed threshold too**, by exact live bytes, and only if collection could delete the old object
   (owner, no hold, roots readable). `cleanAfter` extends DF118's rule by the time a backup still keeps the object: `dead·(L-pin) > live·pin + read-back + requests + minimum duration`.
   The forecast is the longest retention among released backups; with none released, forever. **It places data; no delete uses it.**
2. **Collections between audits** read the registry (one GET) and delete what retired sidecars name; every other gate is unchanged. The prefix is listed at a process's first
   collection, after a failed offload and daily. Root manifests are kept by registry digest; an audit rereads them unless the listing shows the same ETag and size.
3. **Refused deletes** (403, 409, 412, 423) are counted, retried at the next audit, and do not stop the rest; 64 refusals and no success stop the deletes. Deletes run 8 at a time.
   Bytes that a versioned bucket keeps behind a delete marker are reported.
4. **`remote inventory`** (read-only, beside a server): live, dead, pinned, backup-only, unreferenced, missing; per backup what releasing it, or it and all older, frees.

No format, feature or registry change (so none for older engines to refuse; not run against one). No per-item metadata is stored.

## Results (`raw/tables.md`; plan fixed first: `code/PLAN.md`; every current body and every kept backup read back exactly)
Held-out: 60 commits of this repository, 240 virtual days, weekly backups. Candidate / pin:

| backups | byte-days | modeled $ standard, Coldline | |
|---|---|---|---|
| none | 1.00 | 0.93, 0.94 | fewer listings |
| newest 4 kept | 1.00 | 0.89, 0.89 | manifests, listings |
| none released | **0.90** | 0.81, 0.78 | no useless copies |
| unmanaged store | **0.90** | 0.91, 0.83 | no useless copies |
| newest 4 kept, `standard` cleaning prices | **1.04, worse** | 0.85, 0.85 | cleans later than the pin |
| none released, `standard` cleaning prices | **0.73** | 0.69, 0.66 | |

- With `archive` cleaning prices, bytes are equal (nothing is cleaned under either). `still` (nothing dead): same bytes.
- **Never cleaning a pinned object is wrong**: with 4 rolling backups the newest always names it; byte-days 1.28 held out, 1.05 on dev and generated work.
- The stores are small (5-12 MB), so requests weigh more in these dollars than in a large store; only the byte-days column scales.
- Collection with 4000 objects, 8 backups, 2 ms per request, medians of 6 (`raw/scan.jsonl`): between audits **2.7 ms and 3 KB** against 84 ms and 3.58 MB; a repeated
  audit 54 ms, 1.24 MB; deleting 200 objects 160 against 613 ms. A process's first collection costs the same as before.

## Decisions and limits
- **Largest remaining cost: `backup create` reads every remote object back.** Held out, 127-175 MB of the 139-185 MB read. That is DF38's proof contract, which DF119 kept; so did this.
  Retrieval-priced classes make it dominate; cheaper proof means a weaker one, which is the owner's decision.
- Minimum durations are billed whether an object goes early or on time, so collection does not wait (S3, GCS price pages).
- No DeleteObjects batches: deletes are free on S3, parallel ones recover most of the time, and batches need Content-MD5 and per-key error handling for each provider.
- The forecast can be wrong: releasing one short-lived backup early makes all look short; the loss is one extra copy of the live part. Ages are file times (DF118).
- A damaged manifest whose ETag and size do not change is noticed at the next process start, not at each audit; what it protects is known from the verified read.
- The explicit offline `repack` and `tier rebalance` commands still judge remote packs one by one.

## Checks (`raw/tests.txt`) and handoff to DF167
32 existing and 6 new tests in both modes, race detector on 5, four planted defects caught; real processes: `code/cli.sh`, `raw/cli.txt`. No gate was run.
- **Eligibility boundary:** `remoteRoots` is the only authority for a delete (it replaces `remoteCollectAuthority`); `remoteReclaimable` and `pin` are forecasts for placement. A peer
  that rewrites or duplicates remote bodies should ask `remoteReclaimable` first. A new kind of remote object must be known to `remoteEntryForKey`, or inventory reports it as unknown.
- Touched shared code: `maintSelectPacks`, `maintSelectPlacement` (`remoteCompactions` is gone), `del`, `list`, `remoteStatusError`. `CompactPacks` now counts at selection.
- One existing test changed: a call site renamed in `zeros3_consolidation_maintenance_test.go`, same assertions.
- To regenerate on the combined tree: source map, producer identities, costs of the 6 new tests (timings in `raw/tests.txt`).

