# DF99 · Sync, authority replication and batched transfer execution (pair-3 integrator)

**Baseline:** research/next 0fdbf475 (DF97_DF98_INTEGRATED). **Host:** 4 vCPU, Go 1.27.0, no PMU. **Lab:** code/lab.sh (two real signed
`zeros3 serve` processes behind the DF80 netproxy shaper), code/authlane.sh + authprep.sh (A holds V1 then V2 migrated to authority;
B empty for *fresh*, B holding V1 as authority for *update*; every step's destination is compared with the source by `s3tool cmp`:
keys, sizes, SHA-256, content type, metadata). Data chosen before tuning: dev genversions 300 files (gdev); holdout genversions 500 files
(ghold) and python 3.12→3.13 stdlib (py, 937 objects, 3 authoritative). In-process latency lab: code/zeros3_df99lab_test.go.txt (tag df99lab).

## Cost map (pin; raw/base-lookahead.txt, raw/grid1.txt, raw/final-ab-summary.txt)
- `replicate -recursive -authority-closure` ran DF88's 4-ahead pipeline. Each object took 6 requests: source descriptor,
  destination describe, negotiate, destination authority descriptor, export, then import. That is 5 serial RTTs of read-only
  prefix plus 1 serial import. Update cost about 2 RTT/object (50 ms: 83–99 ms/object) and an identical rerun about 1.2 RTT.
- Objects whose closure is declined (fresh destination, or a source object that is not authoritative: 934 of 937 py objects, and 331 of 399 objects in the gdev store after migration) fell
  back to per-object relay and commit in the serial tail, about 3 RTT each. py fresh at 50 ms took 107 s for 18 MB.
- Destination work per object is integrity floor: SHA-256 (chunk check and object digest), MD5 ETag, chunk reads, proof
  reconstruction for imports (about 1.3 ms per 300 KB commit, 2.6 ms per import), and about 5 fsyncs per import (raw/fsync-*).

## Retained changes (zeros3.go)
1. **Batched authority import** (`/_zeros3/v1/authority/import-batch`, discovery `authority_import_batch{,_bytes}`; ≤64 items,
   ≤64 MiB decoded).
   - One signed aws-chunked stream carries several per-object import bodies. awsChunkReader releases no byte before its chunk
     signature verifies, so each item is imported and published from authenticated bytes in stream order, with no batch staging.
   - Each item keeps its own precondition, proof and outcome. A precondition failure fails that item alone and the batch goes on.
     Any other failure stops the batch, because the client may then publish that object by chunks, which must precede later
     items. Later items are answered NotAttempted and imported again on their own.
   - The batch is not atomic. On a lost reply the client re-imports each unresolved item with its original precondition. An
     authority publish is idempotent (manifest identity is matched before the precondition), so there are no duplicate versions.
   - Within a batch, an item whose missing chunks an earlier member carries waits for the next round, as DF88's stale rule does.
     Peers that do not advertise batching keep per-object imports.
2. **One destination descriptor per object.** It now carries the authority fields and is fetched concurrently with the source's,
   and no negotiation happens when the destination already holds the source's authority object. Update: 6.05 → 4.1 requests per
   object; identical rerun: 4.05 → 2.05.
3. **Lookahead 32** (was 4). Little's law fits (raw/grid1.txt): per object ≈ (≈4 RTT occupancy)/L until destination service
   time dominates. Width costs nothing at 0 RTT (raw/grid-lowrtt.txt: 3.5–4.6 ms at every width; CPU lower).
   - Beyond 4 objects, admission is also bounded by 256 MiB of listed object size, which bounds each closure (an export never
     exceeds its missing-chunk bytes). Projection (-incremental) runs carry no sizes and stay at 4.
4. **Declined objects ready together go as one native window**: batched describe, negotiate, bulk relay and one commit batch.
5. **Source partition.** With native batches on both sides, one batched source describe splits the run: ordinary objects go as
   native namespace windows, authoritative ones through the pipeline. Each subset publishes in its own order (windows as always,
   imports in listing order); preconditions and per-object outcomes are unchanged.
6. **Native window accounting.** A chunk is credited to the first committed object carrying it, so later objects count it as
   reused, matching the per-object path. Unique chunks and bytes are unchanged. Needed for exact stats in 4.

## Results (raw/final-ab.jsonl, summary raw/final-ab-summary.txt; medians of 2 interleaved reps, alternating order)
| data | step | 0 ms | 20 ms/1 Gbit | 50 ms/100 Mbit (base → DF99 s) |
|---|---|---|---|---|
| gdev | fresh / update / rerun | 0.36 / 0.56 / 0.42× | 0.14 / 0.13 / 0.12× | 73.6→21.0 / 31.2→5.35 / 18.5→1.77 |
| ghold | fresh / update / rerun | 0.37 / 0.47 / 0.40× | 0.13 / 0.11 / 0.10× | 121.0→32.2 / 51.5→8.37 / 30.5→2.54 |
| py | fresh / update / rerun | 0.16 / 0.20 / 0.19× | 0.02 / 0.03 / 0.03× | 107.4→4.03 / 74.5→2.80 / 35.9→0.89 |
- **A/A** (second copy of the candidate, interleaved): 0.92–1.10.
- **Destination server CPU** is 0.16–0.75× of the pin and requests 0.01–0.20×. Client peak RSS stays 19–32 MiB on both sides.
- **Destination upload bytes** are +0.2–1.4% on transfers (more descriptor fields and window describes), +0.12–0.36 MB on reruns.
- **Fresh at 50 ms/100 Mbit**: gdev takes 21 s against a 13 s wire floor and 16.4 s for plain native replication of the same tree.
  The difference is the 68 authoritative objects, which still run their per-object prefix before a fresh destination declines
  them.

## Rejected and negative results
- **IBLT reconciliation**: at 10^5 keys with 10 differences (raw/projection-100k.txt), the warm projection compare takes 1 RTT when
  identical and 8 rounds (0.41 s at 50 ms) when changed. A cold build costs 2.1 CPU-s, the same O(n) key hashing an IBLT needs; a
  listing takes 6.3 s. An IBLT saves at most about 6 RTT per run, so no second reconciliation was built.
- **Commit floor**: no hash skipped or reused (brief). Pooled chunk reads: allocation is a few percent of commit CPU in the profile.
  fsync grouping across a batch: about 0.2 ms per fsync here; it needs staging before visibility (IDEAS.md).
- **Fixed 1000-object/64 MiB native windows**: not revisited. Plain native replication is within about 1.3× of the wire floor here.

## Tests and qualification
- **zeros3_df99_test.go** (all mutation-checked against the overlap rule):
  - batched vs sequential vs per-object equivalence, with and without bases, including identical reruns;
  - partial failure (conflict continues, an injected error stops the batch, NotAttempted items are re-imported, listing order kept);
  - lost reply (no duplicate versions);
  - protocol: corrupt item, stale precondition, duplicate item, bad magic, zero or too many items, unsigned, oversized, truncated;
  - admission; mixed-namespace partition; partitioned native windows under conflict and failure.
- **zeros3_df88_test.go**: when a fault interceptor is installed, df88ReplicateCur hides the batched-import and native-batch
  capabilities. The DF88 conflict/failure test therefore still injects at the per-object paths the pin used; no assertion changed.
- **Focused regression** (473 tests, raw/focus.re; raw/focus-*.txt): native 437 pass / 36 skip / 0 fail. Retire-all: 433 / 39 / 1.
  The one failure was TestDF88AuthorityPipelineConflictAndFailure, whose interceptor the partition bypassed. It was fixed as above;
  the DF88 and DF99 tests were rerun clean in both modes (raw/focus-note.txt).
- **Targeted race** on the pipeline, batch and partition tests: clean (raw/race-df99.txt). gofmt, vet, toc_check 55/55 and 40/40,
  TestDF45ProducerIdentity (rgProducerSource regenerated, sums unchanged).

## Pair-3 integration (DF99 integrator; research/df99-100-integration)
- **Review of DF100_READY 1ef1136f (engine d8592b01)**: snapshot descriptor codec, overlapped page writes, prune checkpoint, and the
  agreed restore witness. The witness is checked in commitSyncRequest only (session or summary read, 409 SnapshotWitnessFailed,
  nothing written); the client falls back to today's witness. No authority, import or replication hunks.
- **Merge f4014699**: the two discovery-field conflicts were unions. The source map and rgProducerSource were regenerated from the
  combined source (toc_check 55/55 and 40/40; sums unchanged). Authority imports, per object and batched, now refuse witness
  fields (400) rather than publish without the check they ask for (TestDF99AuthorityImportRefusesWitness, mutation-checked).
- **Lanes on f4014699, each once** (raw/integration-*):
  - Combined affected regression (728 tests, the DF99 and DF100 selections without TestAuthority*): native 685/43/0, retire-all
    681/47/0.
  - `validate.sh fast`: 2031 pass, 292 skip, 1 fail.
  - `validate.sh authority`: native 109/11/0; strict retire-all 2238/286/2 plus 4 unexpected skips.
  - An earlier launch of the fast lane was stopped seconds in, before any result, to detach it from the tool's time limit.
- **Failures isolated against the baseline 0fdbf475** (4-way load, interleaved):
  - TestBulkReplicate_ThroughStandardReverseProxy (fast): integrated 9/460, baseline 10/460.
  - TestFB10JournalCursorAndBenignX14 (authority): integrated 0/120, baseline 1/120.
  - TestDF92LooseInventoryConcurrentPublish (authority): the known load flake DF95 and DF97 recorded.
  - Both isolated failures are pre-existing load flakes, and neither batch touches their code.
- **Introduced defect, fixed after the lanes**: four DF99 tests called t.Skip under retire-all, which the strict skip policy
  rejects. They now assert the chunk fallback (and the refusals that need no closure) in that mode instead. All DF99 tests were
  rerun in both modes with no skips. This is the only change after the tested tree (test file only); no lane was rerun.
