# F8 method

## Pins and environment

- Audited source: `a477f50` (DF26 tested engine; `6e24966` DF26 close changes no `*.go`). `origin/research/next`
  at 05:24Z was `3c4fc4f` (DF27 active, ledger only; `zeros3.go` identical to `a477f50`), so no newer closed
  revision exists to recheck. `main` `2ac9cab` used only as the old reader (E4).
- Go 1.27.0 (go.mod), linux/amd64, kernel 6.18, 4 vCPU, 15 GiB, ext4 on virtio; tmpfs for ENOSPC (E9, DF26 tests).
- Binaries built from detached worktrees: `zeros3-a477` (a477f50), `zeros3-f8fix` (a477f50 + F8-001 patch),
  `zeros3-main` (2ac9cab), `faultproxy` (code/faultproxy, stdlib Go).
- No real bucket, cloud, paid service or user store was contacted. The remote is a second `zeros3 serve` on
  loopback (DF22's approach) reached by the engine's own SigV4 client; object traffic to the local store is
  curl `--aws-sigv4`. Credentials are throwaway constants in code/f8lib.sh.
- The VM was shared with the parallel F7 session (F7 METHOD.md); no conclusion here depends on timing (E5/E6
  report bytes and request counts; the two remote-down GET latencies are retry timeouts, not benchmarks).
- Cross-reference: F7 (closed COMPLETE, f25d853) covers read-side trust of remote spans, read indexes, disk-cache
  pages and recalled packs and re-ran the DF21/DF23 damage tests (15/15 PASS); it left remote deletion
  ordering to F8. F8 therefore checked cache reuse only (E5) and did not repeat those tests.

## A. State machine (source trace, zeros3.go @ a477f50)

Lines: section 13g 36382-39250; `isRemoteStub` 37690, `registerRemoteDir` 37706, `remoteRetireStub` 37886,
`offloadObject` 38564, `writeRemoteStub` 38683, `remoteRecall` 38873, `remoteCollect` 38942,
`abortStaleUploads` 39055, `RemoteInit` 38426, `maintSweepTmp` 34550, gc tmp clear 29819.

| state (cold packs dir) | how it arises | collect at a477f50 | after F8-001 patch |
|---|---|---|---|
| full pack, no sidecar | never offloaded | ignored | ignored |
| full pack + `.remote` | offload stopped after sidecar, before stub rename | sidecar removed ("pending"); object becomes orphan | same, only if the file verifies as that pack id |
| stub + `.remote` | published offload | live | live (stub must be readable and sidecar id must match) |
| stub, no sidecar | lost/removed sidecar | object treated as orphan, **deleted** (F8-001) | refused, nothing deleted |
| stub unreadable (EACCES, EIO, dir) | permissions, media | read error = "not a stub" -> pending -> **deleted** (F8-001) | refused |
| stub with damaged magic | 1-byte media damage | "full pack" -> pending -> **deleted** (F8-001) | refused (fails verification) |
| `.remote`, no pack | crash between unlink and retire rename; external loss | retired "now" on every run: kept forever, unreported (F8-006) | unchanged |
| `.remote-retired` | gc/repack/recall replaced the stub | deleted after grace from rename mtime unless another live sidecar names the key | unchanged |
| bundle with some members retired | partial death of a cohort | kept while any member lives (F8-004 cost) | unchanged |
| remote object no sidecar names | interrupted offload | deleted after grace from LastModified | unchanged |

Durability order in offload: hash pass -> upload -> HEAD size -> full GET read-back SHA-256 (never ETag) ->
`remotepack` feature -> per member: pack-id re-hash + read index from local bytes -> sidecar (durable) -> stub
(staged, checked) -> rename over the pack -> dir sync. Recall: DF26 floor -> copy through overlay ->
`verifyPackFile` -> rename over stub -> retire. Offload/recall/collect/init take the exclusive store lock
(E10); status does not. Store identity: keyRoot = `<prefix>/<StoreID>/`, StoreID from FORMAT.json, shared by
filesystem copies (F8-002).

## B/C. Experiments (real binaries unless stated)

| id | what | class | result |
|---|---|---|---|
| E1 | collect with unreadable stub / missing sidecar / damaged magic | reproduced | F8-001 CRITICAL |
| E1d | E1 (magic, nosidecar) with the default 15 min grace, collect 16 min after offload | reproduced | F8-001 at defaults: victim deleted, `k004` lost, verify FAILED |
| E2 | documented stopped-store filesystem copy vs original's gc + collect | reproduced | F8-002 HIGH |
| E3 | lost PUT, corrupted read-back, 35% 503 storm, SIGKILL during upload/recall/collect | reproduced | safe; F8-003 LOW |
| E4 | main (no remotepack) against a remote-tier store | reproduced | refuses every opening command; no change |
| E5 | transfer, stub/metadata, disk cache across restart, churn via online maintenance, remote down, no credentials | measured | F8-005 LOW |
| E6 | keep-last pruning of bundled versions | measured | F8-004 MEDIUM |
| E7 | sidecar beside no pack across repeated collects | reproduced | F8-006 LOW |
| E8 | remote init with REMOTE.json missing | reproduced | F8-007 LOW |
| E9 | real ENOSPC (tmpfs) at feature write / stub write during offload | reproduced | safe: nothing published, rerun completes, orphan reused |
| E10 | offload/recall/collect/init while serving | reproduced | all refused (exclusive lock) |
| E11 | two independent stores, same bucket and prefix, collect both | reproduced | isolated by StoreID keyRoot; nothing deleted |
| P1 | F8-001 patch: Go regression test unpatched/patched, DF22/DF23 remote + DF26 ENOSPC tests | Go tests | fails 3/3 before, all pass after |

Oracle everywhere: `gen_bodies.py` writes deterministic bodies and `oracle.txt` (key, SHA-256); every
acknowledged key is read back through a running server with signed GETs; `verify -deep` where relevant.

Source checks with no finding: the three local reads in offload (hash, upload, pack-id re-hash) - a bad upload
read must repeat identically in the hash pass to survive read-back; disk cache removes only non-`.rpc`
files; `abortStaleUploads` reads one ListMultipartUploads page (converges over runs).

## Not run / limits

Full root suite NOT RUN; full `-race` NOT RUN (focused `-race` on the patch PASS, raw/p1_patch_race.txt); real S3 providers, provider semantics (eventual
listing, LastModified clocks), real power loss, real media faults: NOT RUN (process kill and tmpfs ENOSPC
only). Clock skew between host and remote was not injected (collect compares remote LastModified to the
local clock; with a remote clock ahead, orphans age slower, behind, faster - source trace only). Online
concurrency of remote commands is excluded by the lock (E10), not tested beyond refusal. F7 owns cache
trust; E5 checked only reuse across restart and clean re-fetch. Scale: tens of objects, MB-sized stores.
