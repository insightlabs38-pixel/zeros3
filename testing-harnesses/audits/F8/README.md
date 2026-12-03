# F8 · Remote storage, durability and lifecycle

Audit of ZeroS3's remote pack tier (`remote init|offload|recall|collect|status`, rebalance offload,
stub/sidecar/read-index lifecycle, online maintenance over stubs) at the DF26 tested engine `a477f50`
(unchanged through `research/next` `3c4fc4f`). Real binaries, a second `zeros3 serve` as the disposable
bucket over the engine's SigV4 client, a fault proxy, SIGKILL and tmpfs ENOSPC. Details: [METHOD.md](METHOD.md),
[REPRODUCE.md](REPRODUCE.md), [FINDINGS.tsv](FINDINGS.tsv), [patches/](patches/README.md), [STATE.md](STATE.md).

## Answer to the principal question

Offload, recall and the fault paths preserve acknowledged content: lost or corrupted uploads publish nothing,
503 storms and SIGKILL during upload, recall and collect converge on rerun, ENOSPC at the feature or stub
write publishes nothing or leaves a safe pending state, old binaries refuse the store, and remote commands
refuse a served store.
**Remote collection does not:** it deletes live bodies when local stub state is ambiguous (F8-001), and a
documented filesystem backup of a remote-tier store is not a backup (F8-002).

## Findings

| id | sev | status | one line |
|---|---|---|---|
| F8-001 | CRITICAL | CONFIRMED | `remote collect` deletes a live object's only body when its stub is unreadable (EACCES/EIO), has 1 damaged header byte, or lost its sidecar; read error = "not a stub". Reproduced at the default 15 min grace. Patch + regression test in patches/. |
| F8-002 | HIGH | CONFIRMED | A stopped-store filesystem copy (docs/OPERATIONS.md) shares StoreID and keyRoot; the original's gc + collect deletes bodies the restored copy needs (`k000`, `k001` lost, verify FAILED). |
| F8-004 | MEDIUM | CONFIRMED | Dead bundle members stay billed forever while one member lives (19.2 MB stored for 4.8 MB current data); status reports 9.6 MB. |
| F8-003 | LOW | CONFIRMED | A killed recall's pack-size `recall-*.tmp` (and `stub-*.tmp`) is never swept by online maintenance. |
| F8-005 | LOW | CONFIRMED | Online maintenance rewrites partly dead stubs locally (downloads ~1.28x live bytes) and never re-offloads them. |
| F8-006 | LOW | CONFIRMED | A sidecar beside no pack is re-stamped "retired now" every collect: kept forever, invisible in status. |
| F8-007 | LOW | CONFIRMED | With REMOTE.json missing, `remote init` re-points a store with stubs at any bucket/prefix. |

## Ranked fixes for Claude (and DF31 online maintenance)

1. F8-001: apply `patches/F8-001_collect_fail_closed.patch` (collect fails closed; retire keeps sidecars on
   probe errors). Until then, do not run `remote collect` on a store whose cold directory may be damaged.
2. F8-002: document now that a filesystem copy of a remote-tier store is not self-contained (use bundle
   export, or bucket versioning/retention longer than backup retention); then a per-copy identity in
   REMOTE.json so a copy refuses collect until re-initialised, and a `status` check of live sidecars.
3. F8-006/F8-007: report sidecars without packs; refuse re-init when stubs exist and the config is unreadable.
4. DF31: sweep `recall-`/`stub-` staging (F8-003); re-offload or skip remote stubs in maintenance rewrites
   (F8-005); a remote compaction plus honest stored/dead byte reporting (F8-004).

## Metrics handed to F10 (raw/e5_economics.txt, raw/e6_bundle_dead.txt)

Offload of 9 packs (4,607,254 B): 9 PUT, 9 HEAD, 18 GET / 4,759,977 B read back (transfer 2.03x pack bytes);
stubs allocate 94,208 B (2.0%). Cold first read 60 GET = pack bytes; restart with disk cache: 0 requests;
without cache: 60 GET again. Remote down: offloaded GET 500 after 1.2 s, hot PUT/GET and maintenance fine;
no credentials: 500 in 0.01 s. Churn (70% deleted): 26 GET / 1,467,214 B to rewrite 1,150,863 B.

Not run: full suite and full `-race` (focused `-race` on the patch passed), real S3 providers, clock skew, real power loss or media faults.
