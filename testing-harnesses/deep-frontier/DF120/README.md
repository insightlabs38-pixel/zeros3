# DF120 · Peer repair: lost manifests, one publish barrier per batch, stable-tier economics

Baseline research/next ad28b485 (DF117_DF118_INTEGRATED), shared with DF119. Starting point F37 (fault
domains, repair, recovery). No new dependency, no persistent format change. Same-domain lab only: every store,
peer and parity file sits on one local disk behind local HTTP shaping (1 ms per request); no independent
failure domain is claimed.

## Engine changes (zeros3.go, peer repair section)
1. **Lost manifests repaired by recorded digest (A).** A lost pack takes its inline manifest records with it,
   and the baseline then cannot name the chunks those roots need: it reports nothing to repair and fails the
   deep verify. Reachability now records each live manifest it cannot read (journal UUID and digest); repair
   fetches it from the peer by that digest (`GET /_zeros3/sync/chunks/<sha>?manifest=<uuid>`; the server falls
   back to manifests/<uuid>.json when no packed record serves the digest; an older server ignores the query),
   re-hashes it, checks it decodes and names the UUID, writes manifests/<uuid>.json durably (never rewriting a
   damaged packed record) and rescans. GC stays closed while any live manifest is unreadable.
2. **Presence scan first (B).** Damage is located by a presence scan; the deep scan (re-hash of every live
   chunk) runs when presence finds nothing or finds in-place damage, and a second round repairs what the final
   deep verify finds. Success still requires the full deep verify after the last write (Scan field reports which).
3. **One publish barrier per bulk batch (B).** Verified chunks of a bulk batch are staged as they arrive, then
   fsynced in parallel, renamed and each touched directory fsynced once (casFlushFilesWith, replace), then each
   is re-read and re-hashed (first verified read) before it counts as repaired. The baseline paid a file fsync,
   a rename and a directory fsync per chunk in stream order. An unpublished remainder falls back to one request
   per digest, so every digest keeps its own outcome.

## Results (code/ab.sh rotation base/cand/base-aa, one process per run; raw/b-*.jsonl, raw/b-phases.txt)
Real histories (redis, curl, nginx: 30 git versions each, raw/build-*.jsonl), one lost pack, seeds 101-103:
- **Baseline ad28b485 repaired 0 of 9** (deep verify fails; it sees few or no bad chunks because the lost
  manifests hide them). **Candidate repaired 9 of 9**: 123-2,643 manifests and 131-2,632 chunks per case,
  deep verify OK, every oracle object exact. Wall over both runs: redis 310-545 ms, curl 1.08-1.86 s, nginx 150-536 ms.
- **Batch barrier vs the previous checkpoint 0f5df777 (same guarantee)**: faster in 9 of 9 pairs, 0.56-0.87 of
  the mean of the two 0f5df777 runs; A/A spread up to 30% (curl 101). The chunk step itself fell 3-9x
  (redis 251-777 to 64-165 ms, curl 518-780 to 170-324 ms; raw/b-phases.txt). Neutral on syn3 (few large
  chunks: 3.85-3.89 s vs 3.72-3.86 s).
Synthetic syn3 (4,000 objects, 12 steps, 360 packs, 2.16 GB):
- 4 lost packs, seeds 101-103: both repair; candidate 3.77-4.16 s vs baseline 4.99-5.75 s (seed 102 rerun
  after a build overlapped it; presence scan
  instead of re-hashing every live chunk).
- 20 corrupt records: seed 101 hit a manifest record, baseline fails, candidate repairs (5.96 s, two deep
  scans); seeds 102-103 equal (4.92-4.93 vs 4.85-4.98 s).
- First verified read of an affected key during repair (READER=true, seeds 104-106): 154-182 ms vs
  1.20-1.35 s; whole repair 4.16-4.17 s vs 5.17-5.49 s.
## Stable-tier redundancy (C; code/f37.sh, stable.py, protect-range.patch; raw/c-*.jsonl)
CReal histories (redis, curl, nginx: 30 git versions each, raw/build-*.jsonl), one lost pack, seeds 101-103:
- **Baseline ad28b485 repaired 0 of 9** (deep verify fails; it sees few or no bad chunks because the lost
  manifests hide them). **Candidate repaired 9 of 9**: 123-2,643 manifests and 131-2,632 chunks per case,
  deep verify OK, every oracle object exact. Wall over both runs: redis 310-545 ms, curl 1.08-1.86 s, nginx 150-536 ms.
- **Batch barrier vs the previous checkpoint 0f5df777 (same guarantee)**: faster in 9 of 9 pairs, 0.56-0.87 of
  the mean of the two 0f5df777 runs; A/A spread up to 30% (curl 101). The chunk step itself fell 3-9x
  (redis 251-777 to 64-165 ms, curl 518-780 to 170-324 ms; raw/b-phases.txt). Neutral on syn3 (few large
  chunks: 3.85-3.89 s vs 3.72-3.86 s).
Synthetic syn3 (4,000 objects, 12 steps, 360 packs, 2.16 GB):
- 4 lost packs, seeds 101-103: both repair; candidate 3.77-4.16 s vs baseline 4.99-5.75 s (seed 102 rerun
  after a build overlapped it; presence scan
  instead of re-hashing every live chunk).
- 20 corrupt records: seed 101 hit a manifest record, baseline fails, candidate repairs (5.96 s, two deep
  scans); seeds 102-103 equal (4.92-4.93 vs 4.85-4.98 s).
- First verified read of an affected key during repair (READER=true, seeds 104-106): 154-182 ms vs
  1.20-1.35 s; whole repair 4.16-4.17 s vs 5.17-5.49 s.
## Proof and qualification
- Success means the full deep verify after the last repair write, unchanged from the baseline.
- go test -run TestDF120 (12 tests: each lost pack, open segment, corrupt manifest records, lost manifest files,
  peer faults, interrupted repair, GC closed while manifests are unread, format unchanged, authority closure,
  lost pack index, presence-then-deep, batch crash cuts): ok. TestDF120RepairBatchCrashCuts SIGKILLs repair
  at seven boundaries of the batch barrier; a restarted repair completes and every root is exact.
- go test -run 'Repair|Scrub|SyncChunk|Bulk|Manifest' -count=1: ok 59 s (includes the authority repair SIGKILL
  qualification, which now crosses the batch barrier).
- A store repaired with every pack lost verifies deep OK with the unpatched baseline binary (raw/a-manifest.txt).
- Integration qualification (DF119 raw/qualification.txt): under the authority lane's retire-all mode committed
  data is retired onto delta bodies, so packs hold no CDC data chunks to lose or corrupt; the four tests that
  need packed data chunks (interrupted, pack index lost, presence-then-deep, batch crash cuts) are CDC-specific.
## Interface for DF119
- Persistent formats, CLI flags and the bulk protocol are unchanged.
- `GET /_zeros3/sync/chunks/<sha256>?manifest=<uuid>`: new optional query; the server serves the digest, else
  manifests/<uuid>.json if it hashes to the digest. An older peer ignores it: a lost manifest is then reported
  in manifest_failures and the run fails its deep verify, as the baseline did.
- `repair` JSON/text stats add bad_manifests, manifests_repaired, manifest_failures and scan (omitempty).
- Internal: Verify wraps verifyReach (reachabilityResult.unreadManifests); repairLocate/repairScan;
  casFlushFiles wraps casFlushFilesWith(files, replace). DF119's changes (managed backup) touch none of these;
  a store restored from an artifact is an ordinary store and repairs the same way (DF119's planned test).
## Remaining integration gaps
- The manifest step makes one request per manifest: on curl 102 it is 0.86 s of 1.66 s (fetch 80% of worker
  time). Batching it needs a digest-only bulk manifest fetch, a protocol extension left to IDEAS.
- Same-domain lab only; no claim about independent failure domains.
- Merge with DF119 and repository-wide qualification are DF119's.
