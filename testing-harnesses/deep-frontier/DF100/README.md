# DF100: snapshot publication, history and restoration architecture

Baseline research/next 0fdbf475 (DF97_DF98_INTEGRATED), common with DF99. Loopback fixtures, 4 vCPU, ext4
(fsync about 0.16 ms), no PMU. Lab harnesses are in code/ behind tag df100lab (not in root discovery);
ab.sh runs pin, candidate and an A/A copy of the pin in rotated order, and absum.py takes medians (3 rounds).

**Cost map (pin, 30k keys).** Legacy publish costs 80-160 ms CPU and 55 MB, about 70% of it `json.Marshal`.
Paged publish costs 120-400 ms: legacy JSON for the portable identity, row encoding, and one serial
write+fsync per new page. The first show of a new snapshot runs a full decode (70-90 ms legacy, 140-170 ms
paged, 25/83 MB); a memo hit costs 5-10 ms. Page boundaries are already content-defined (keyed HMAC cut over
4 KiB), so DF89's "count-ordered pages" lead is stale. In key order, 1/5/20% clustered change rewrites
6/26/92 of 440 pages. 1% random change rewrites 229 of 444, which is the occupancy bound
444(1-e^(-300/444)) ≈ 218 that any layout with this page size has. After a prune of 360k of 400k versions,
reopen costs 0.9-1.3 s and 437 MB: no checkpoint existed (the live trigger counts distinct rows), so the
open replays every archive record and then every prune frame. Even on top of a checkpoint, replaying the
prune frames alone costs 0.7 s and 401 MB (decoding history pages plus JSON prune payloads). Restore costs
2.1-2.3 RTT/key serially: the ordered commit plus the witness read issued after entry k-1 finishes.

**Retained changes (frozen engine d8592b01, zeros3.go blob c362973f).**
1. *Checkpoint after a large prune.* Once a prune has retired at least nsPublishFloor (16k) versions, it
   publishes the existing V4 namespace checkpoint (nsConsolidate(true)), bound to the journal offset,
   sequence and CRC of its last frame, provided the open owns its segments and publishes checkpoints. There
   is no new format, and old builds read the same V4 file. The prune is durable before this step; a failed
   or interrupted publication only leaves the next open replaying, as before. Reopen after the prune:
   **0.11x wall, 0.20x CPU, 0.10x alloc**. Apply pays +160 ms and +7 MB once (raw/ab-history.txt). The fill
   and the reopen before the prune are unchanged.
2. *Canonical descriptor codec.* An encoder writes json.Marshal's exact bytes without reflection: plain
   strings are copied, while other strings and the time go through json itself. A strict parser accepts
   only that canonical form with plain strings; every other input goes to json.Unmarshal, so frames
   decode, and fail, as before. Differential test plus a 5-minute fuzz run (2.2M execs) against
   encoding/json. Legacy publish **0.09-0.18x CPU, 0.16x alloc**. First show 0.42-0.77x CPU legacy and
   0.44-0.58x paged (raw/ab-publish.txt).
3. *Overlapped page writes.* Up to 8 writers check or write the new pages while the tree is built. The
   index frame is written only after every writer finished and the page directory synced, so a partial
   snapshot is never visible. A shared page that differs still fails the publication. Paged publish:
   **0.31-0.42x wall**, CPU 0.66-0.81x (raw/ab-publish-writers.txt).
4. *Snapshot witness inside the restore commit* (contract proposed to and confirmed by DF99; see STATE).
   `witness_snapshot` and `witness_session` are additive commitSyncRequest fields, advertised as
   `commit_snapshot_witness` (docs/ZEROS3_PROTOCOL.md). The server checks the restore's snapshot session
   in O(1), the same check a describe naming it makes, and falls back to a validated full read, before any
   chunk read, precondition or write; on failure it answers 409 and writes nothing. The client uses it
   only when snapshot and destination are one server and a session is open. On refusal it runs the
   incumbent restoreWitness and commit, so outcomes and error text are unchanged; the deletion witness
   contract is kept, not relaxed. Same-store restore: **0.55x wall at 5 ms RTT, 0.52x at 20 ms, 0.68-0.81x
   at 0 ms**, CPU about 1.0x, 4.0 requests/key (raw/ab-restore.txt). A first version re-read the summary on
   every commit, which re-hashes the whole descriptor (O(n^2), +30-57% CPU); it was replaced by the session check.

**Rejected or bounded (measured).** An authenticated summary record beside the descriptor would save only
the first decode per snapshot per process (now 38-53 ms legacy, 55-90 ms paged at 30k keys). Writing it at
publish without a decode cannot prove that the page codec round-trips, and a server restart's first
scheduled mark decodes every snapshot for its roots anyway. Seeding the memo at publish is rejected for the
same soundness reason. Path-copying page reuse: unchanged pages are already never rewritten (0% change
gives 0 new pages); skipping row encoding of unchanged leaves would save at most about 30 ms per 30k
entries and needs a freshness rule for the previous tree. Smaller pages would halve the bytes rewritten by
random change but double files and fsyncs; the page constants are shared with namespace metadata pages. A
rows-based replay-debt trigger published once more during fill but reopen stayed at 0.94x, because
checkpoint load scales with retained versions (raw/ab-history-debt-rejected.txt); it was reverted (IDEAS).
Batch restore commit: the existing native batch commit runs items in parallel (no publication order, no
per-entry witness), so an ordered batch needs a new endpoint and a lost-reply rule (IDEAS). A Minuet-style
copy-on-write live namespace would make creation O(1) but replaces the namespace engine; capture is 12 ms.

**Literature.** Minuet: copy-on-write path copying with copied-to ids and fence-key validation (why O(1)
creation needs a versioned live tree). Sprite LFS: a checkpoint plus roll-forward, with recovery bounded by
log written since the checkpoint (prune checkpoint; IDEAS byte rule). Gupta et al.: incremental
maintenance versus recomputation when much of the base is deleted (republish rather than replay prune
deltas). Bakhvalov ch. 2 and 8: A/A controls, spread investigation, temporary allocations.

**Tests (zeros3_df100_test.go).** Codec differential and fuzz tests. Prune checkpoint: covers the last
frame, floor, checkpoints off, concurrent writes, damaged checkpoint (truncated: refused; flipped byte:
exact replay). Seven child-process crash cuts, from before the checkpoint through freeze, sync, rename and
swap, each equal to an independent full-replay oracle with deep verify. Page writers: identity, damaged
shared page, a kill mid-writers (no snapshot, orphan pages swept, verify clean). Same-store restore
equivalence at widths 2/8/64, legacy and paged, witness on and off, with two mutants caught. No existing
test, assertion or lane changed.

**Qualification (contributor).** Targeted race on the page writers, the prune checkpoint under concurrent
writes and the DF89 restore/memo tests: clean (raw/race-df100.txt). Focused regression on the frozen engine
(487 tests: snapshot, bundle, prune, history, checkpoint, namespace, restore, sync, commit, maintenance,
FB02/FB11, DF89/90/93; raw/focus-*.txt) on engine ac32b546: native 475 pass, 12 skip, 0 fail;
ZEROS3_G1_RETIRE_ALL 471/12/4. The 4 are native-lane authority tests (RevertRestoresCDC,
ClosureSyncReplication, BaseRetentionAfterNamespacePruning, ZN7ModelHistory), which fail identically on
baseline 0fdbf475 under retire-all (raw/focus-retire-pin-check.txt). The frozen engine d8592b01 differs from
ac32b546 only in source-map comments (toc_check 55/55, 40/40) and rgProducerSource. After the
regeneration, TestDF45ProducerIdentity and TestDF100* pass, rgProducerSums is unchanged, and gofmt and vet
are clean. Not run, by policy: validate.sh lanes (DF99's, on the combined tree), authority-race, broad race,
root.

**For DF99 (integrator).** Changed paths: zeros3.go, zeros3_df100_test.go, docs/ZEROS3_PROTOCOL.md,
testing-harnesses/deep-frontier/DF100/. Wire: syncCommitRequest gains witness_snapshot and witness_session;
syncDiscoveryResponse gains commit_snapshot_witness (set after `d.NativeStream = true`). Your integration
item stands: refuse non-empty witness fields on authority imports. No persistent-format change: the V4
checkpoint, descriptor bytes, page layout and feature markers are as before. Regenerate the source map
(DF98 code/srcmap.py) and rgProducerSource on the combined tree.
