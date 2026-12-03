# DF26 · Running out of disk and memory without losing the way back

**Verdict: DF26_EFFECTIVE**, for the scope below. Before DF26, a full disk could leave a store stuck. One journal
`ENOSPC` poisoned all writes until restart. Uploads could take the last blocks that DELETE and GC need.
Maintenance near full failed the whole pass, including the reclaiming part. Upload memory grew with the number
of open connections. All four are fixed in the default engine, and each has a test that fails on the old
behaviour. Filesystems are small dedicated tmpfs mounts, so these are real `ENOSPC` errors, not simulated.
Real media, power loss and real cloud were NOT RUN.
[Method](METHOD.md) · [Reproduce](REPRODUCE.md) · [Ledger](LEDGER.md) · [Raw](raw/)

## Engine changes (`zeros3.go`, all default; no persistent format change)

| Change | Before | After (evidence) |
|---|---|---|
| **Journal `ENOSPC`/`EDQUOT` on write is transient** when the rollback (truncate + fsync) is durable. A failed fsync, any other write error, or a failed rollback still poisons. | One out-of-space append poisoned every later write until reopen. | Writes resume in the same process once space is freed (`TestDF26DiskFullRecovery`, `TestDF26InsufficientStorage`, updated `TestFB01WriterRollback`). The later put is checked after reopen. |
| **Free-space floor for payloads** (`serve -reserve-free-mib`, default 1% of the filesystem, 4–256 MiB). PUT and UploadPart are refused before the body is read if the declared length, plus bodies still in flight, would cross it. A body's reservation shrinks as it is read, so nothing is counted twice. | Bodies streamed until `ENOSPC` (500 InternalError), and could take the blocks DELETE needs. | 24 MiB tmpfs: refusal at 5.1 MB free in ~1.1 ms. A 32 MiB PUT sends **0 bytes** with `Expect: 100-continue` and 0.45–0.86 MiB without. Gate off: all 32 MiB. DELETE, abort, prune and maintenance then reclaim and PUTs resume with no restart ([diskfull](raw/diskfull.jsonl)). |
| **Out of space is `507 InsufficientStorage`** for PUT, UploadPart, Copy, Complete and DELETE. | 500, so SDKs resent whole bodies. | `S3_COMPAT.md` deviation. |
| **Maintenance defers rewrites that would leave under ¼ floor**. Dead files and fully dead packs are always reclaimed. | A repack carry hitting `ENOSPC` failed the whole pass. | Churn, 40 rounds × seed: control 70 failed passes in 5 of 5 completed runs. In 3 of 8 control runs maintenance could not run even with all space back. Candidate: **0 failures in 16/16**, PUTs median 267 vs 275 ([churn](raw/churn.jsonl)). A rule keeping the whole floor got ~170 (rejected). |
| **Caches yield, recall refuses near the floor.** The remote page cache skips pages and gives back half its space under 2× the automatic floor (`disk_skips` in stats). The plan cache writes nothing there. `remote recall` refuses a pack that would cross the floor. | The 1 GiB page cache could fill the disk during reads. | Without the yield, cold reads drove free space under the floor. With it, 444 pages skipped, 0 written, all reads verified exact. Recall restored 1 pack, refused the next, left no staging, and completed once space returned. |
| **Bounded concurrent uploads** (`serve -max-concurrent-uploads`, default 4/CPU, ≥8). Waiters queue FIFO up to 30 s, then get `503 SlowDown`. A client that leaves frees its place. | Upload memory grew linearly with connections (~2.5–3 MiB RSS each). | 96 × 16 MiB concurrent PUTs: peak RSS +53/+65 MiB vs +208/+244 unbounded, same wall time (3.0–3.4 s). At 192: +96/+143 vs +301/+383 MiB, 0–12% slower ([memory](raw/memory.txt)). |

## Invariants checked (oracle at every reopen; [method](METHOD.md))

Acknowledged bodies read back exactly after every reopen, and deep verify passes. A refused or failed request is
either invisible or, for a key whose last request failed, holds that body or the previous one. Delete failures
count as possibly not applied. No `tmp/` staging survives. Free space after a refused stream returns to within
256 KiB. Churn ran 16 seeds × 40 rounds: 4,327 acknowledged PUTs, 640 refused, 2,686 DELETEs (373 failed with 507) and
640 maintenance passes, plus one final pass per run. Another tenant took every block at random points (424
times), so `ENOSPC` landed in the journal, segments, packs, prune and maintenance. There were 208 reopens in
total (13 per run). No acknowledged body was lost and none became visible without being written.

## Qualification

Tested engine `a477f50` ([receipt](raw/qualification.txt)). Root suite once, one compiled binary in 10 disjoint
partitions: **1864 PASS, 231 SKIP, 0 FAIL**. Targeted race: 0 races. Journal fuzz targets pass. Vet, source maps,
standalone stdlib-only build and identity all pass. No format change: the DF25 binary verifies (deep) and
collects a DF26 store.

## Not done, limits, handoffs

- **Not investigated in DF26:** recovery cost at growing populations (journal/checkpoint replay, locator rebuild);
  the DF21/DF22 open numbers stand unchanged. Fault cuts at locator spill/merge and DF25 structural
  dependencies (unchanged code paths). Real power loss, real devices, real cloud: NOT RUN.
- **The floor only applies at admission.** Authority import, replication batch ingest and CopyObject are not
  gated, and still meet `ENOSPC` cleanly (507). Unknown-length (chunked) bodies are admitted while the floor
  holds and may use it until `ENOSPC`, which they release ([diskfull](raw/diskfull.jsonl): 9–11 MB sent).
- **A declared length is an upper bound**, so near the floor a body that would deduplicate can be refused.
- **GET memory is unbounded**: +225–627 MiB peak RSS for 192 concurrent 16 MiB GETs. The DF27 scheduler should
  get a GET/read-ahead budget. Primitives for DF27: `spaceGate.admit/spare` (free-space reservations, floor/div
  margins), `slotGate` (FIFO slots, `waits`/`shed` counters), `MaintReport.space_deferred`, `disk_skips`.
- `zeros3_fb12_records_test.go` is not gofmt-clean under Go 1.27.0 at the baseline `fc57cd2` (pre-existing, untouched).
